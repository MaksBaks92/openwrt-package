package magitrickle

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"magitrickle/app"
	"magitrickle/constant"
	"magitrickle/models"
	"magitrickle/pkg/errors"
	"magitrickle/utils/dnsMITMProxy"
	"magitrickle/utils/netfilterTools"
	"magitrickle/utils/recordsCache"

	"github.com/rs/zerolog/log"
)

var (
	ErrAlreadyRunning           = errors.New("application is already running")
	ErrGroupIDConflict          = errors.New("group ID already exists")
	ErrRuleIDConflict           = errors.New("rule ID conflict within group")
	ErrConfigUnsupportedVersion = errors.New("unsupported configuration version")
	ErrInvalidGroupIndex        = errors.New("invalid group index")
	ErrAppNotRunning            = errors.New("application is not running")
)

// AppOptions содержит опции для создания приложения
type AppOptions struct {
	ConfigPath        string
	SkipConfigLoad    bool
	MaxGroups         int
	ConnectionTimeout time.Duration
	MetricsEnabled    bool
}

// DefaultAppOptions возвращает опции по умолчанию
func DefaultAppOptions() *AppOptions {
	return &AppOptions{
		ConfigPath:        constant.DefaultConfigPath,
		SkipConfigLoad:    false,
		MaxGroups:         100,
		ConnectionTimeout: 5 * time.Second,
		MetricsEnabled:    true,
	}
}

// App представляет основную структуру приложения с улучшенной архитектурой
type App struct {
	// Состояние приложения
	enabled atomic.Bool
	mu      sync.RWMutex

	// Конфигурация
	config  models.AppConfig
	options *AppOptions

	// Компоненты
	dnsMITM      *dnsMITMProxy.DNSMITMProxy
	nfHelper     *netfilterTools.Helper
	recordsCache *recordsCache.Records
	groups       []*Group
	dnsOverrider *netfilterTools.PortRemap

	// Каналы управления
	shutdownCh chan struct{}
	errorCh    chan error

	// Метрики и мониторинг
	metrics *AppMetrics
	health  *HealthChecker
}

// AppMetrics содержит метрики приложения
type AppMetrics struct {
	GroupsTotal      atomic.Int64
	RulesTotal       atomic.Int64
	DNSRequestsTotal atomic.Int64
	CacheHits        atomic.Int64
	CacheMisses      atomic.Int64
	Errors           atomic.Int64
}

// HealthChecker проверяет состояние компонентов
type HealthChecker struct {
	mu     sync.RWMutex
	checks map[string]HealthCheck
}

// HealthCheck представляет проверку здоровья компонента
type HealthCheck struct {
	Name        string
	Status      string
	LastChecked time.Time
	Error       error
}

// New создаёт новый экземпляр приложения с опциями
func New(opts *AppOptions) (*App, error) {
	if opts == nil {
		opts = DefaultAppOptions()
	}

	a := &App{
		config:     constant.DefaultAppConfig,
		options:    opts,
		groups:     make([]*Group, 0, opts.MaxGroups),
		shutdownCh: make(chan struct{}),
		errorCh:    make(chan error, 10),
		metrics:    &AppMetrics{},
		health:     &HealthChecker{checks: make(map[string]HealthCheck)},
	}

	if !opts.SkipConfigLoad {
		if err := a.LoadConfig(); err != nil {
			log.Error().Err(err).Str("path", opts.ConfigPath).Msg("failed to load config file")
			// Продолжаем с конфигурацией по умолчанию
		}
	}

	// Валидация конфигурации
	if err := a.validateConfig(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Инициализация метрик если включены
	if opts.MetricsEnabled {
		a.initMetrics()
	}

	return a, nil
}

// validateConfig проверяет корректность конфигурации
func (a *App) validateConfig() error {
	if a.config.DNSProxy.Host.Port < 1 || a.config.DNSProxy.Host.Port > 65535 {
		return fmt.Errorf("invalid DNS proxy port: %d", a.config.DNSProxy.Host.Port)
	}

	if len(a.config.Link) == 0 {
		return fmt.Errorf("no network links configured")
	}

	// Проверяем существование интерфейсов
	for _, link := range a.config.Link {
		if _, err := net.InterfaceByName(link); err != nil {
			log.Warn().Str("interface", link).Err(err).Msg("interface not found")
		}
	}

	return nil
}

// Config возвращает копию конфигурации для безопасного чтения
func (a *App) Config() models.AppConfig {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.config
}

// UpdateConfig обновляет конфигурацию приложения
func (a *App) UpdateConfig(config models.AppConfig) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Валидируем новую конфигурацию
	oldConfig := a.config
	a.config = config

	if err := a.validateConfig(); err != nil {
		a.config = oldConfig
		return fmt.Errorf("config validation failed: %w", err)
	}

	// Применяем изменения если приложение запущено
	if a.enabled.Load() {
		if err := a.reloadComponents(); err != nil {
			a.config = oldConfig
			return fmt.Errorf("failed to reload components: %w", err)
		}
	}

	log.Info().Msg("configuration updated successfully")
	return nil
}

// reloadComponents перезагружает компоненты с новой конфигурацией
func (a *App) reloadComponents() error {
	// TODO: Реализовать горячую перезагрузку компонентов
	return nil
}

// Groups возвращает безопасную копию списка групп
func (a *App) Groups() []app.Group {
	a.mu.RLock()
	defer a.mu.RUnlock()

	groups := make([]app.Group, len(a.groups))
	for i, g := range a.groups {
		groups[i] = g
	}
	return groups
}

// GetGroupByID возвращает группу по ID
func (a *App) GetGroupByID(id string) (app.Group, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for _, group := range a.groups {
		if group.ID.String() == id {
			return group, nil
		}
	}
	return nil, fmt.Errorf("group not found: %s", id)
}

// ClearGroups безопасно отключает и удаляет все группы
func (a *App) ClearGroups() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	var errs []error
	for _, g := range a.groups {
		if err := g.Disable(); err != nil {
			errs = append(errs, fmt.Errorf("failed to disable group %s: %w", g.ID, err))
		}
	}

	a.groups = a.groups[:0]
	a.metrics.GroupsTotal.Store(0)
	a.metrics.RulesTotal.Store(0)

	if len(errs) > 0 {
		return fmt.Errorf("errors during group cleanup: %v", errs)
	}
	return nil
}

// AddGroup добавляет новую группу с валидацией
func (a *App) AddGroup(groupModel *models.Group) error {
	if groupModel == nil {
		return errors.New("group model cannot be nil")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// Проверка лимита групп
	if len(a.groups) >= a.options.MaxGroups {
		return fmt.Errorf("maximum number of groups reached: %d", a.options.MaxGroups)
	}

	// Проверка уникальности ID группы
	for _, group := range a.groups {
		if groupModel.ID == group.ID {
			return ErrGroupIDConflict
		}
	}

	// Проверка уникальности rule.ID внутри группы
	seenRuleIDs := make(map[[4]byte]struct{})
	for _, rule := range groupModel.Rules {
		if _, exists := seenRuleIDs[rule.ID]; exists {
			return ErrRuleIDConflict
		}
		seenRuleIDs[rule.ID] = struct{}{}
	}

	// Создаем новую группу
	grp, err := NewGroup(groupModel, a)
	if err != nil {
		return fmt.Errorf("failed to create group: %w", err)
	}

	a.groups = append(a.groups, grp)

	// Обновляем метрики
	a.metrics.GroupsTotal.Add(1)
	a.metrics.RulesTotal.Add(int64(len(groupModel.Rules)))

	log.Info().
		Str("id", grp.ID.String()).
		Str("name", grp.Name).
		Int("rules", len(groupModel.Rules)).
		Msg("added group")

	// Если приложение запущено, включаем группу
	if a.enabled.Load() {
		if err := a.enableGroup(grp); err != nil {
			// Откатываем добавление группы
			a.groups = a.groups[:len(a.groups)-1]
			a.metrics.GroupsTotal.Add(-1)
			a.metrics.RulesTotal.Add(-int64(len(groupModel.Rules)))
			return fmt.Errorf("failed to enable group: %w", err)
		}
	}

	return nil
}

// enableGroup включает группу с обработкой ошибок
func (a *App) enableGroup(grp *Group) error {
	if err := grp.Enable(); err != nil {
		return fmt.Errorf("failed to enable: %w", err)
	}

	if err := grp.Sync(); err != nil {
		// Пытаемся отключить группу при ошибке синхронизации
		_ = grp.Disable()
		return fmt.Errorf("failed to sync: %w", err)
	}

	return nil
}

// RemoveGroupByID удаляет группу по ID
func (a *App) RemoveGroupByID(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	for i, group := range a.groups {
		if group.ID.String() == id {
			return a.removeGroupByIndex(i)
		}
	}
	return fmt.Errorf("group not found: %s", id)
}

// removeGroupByIndex удаляет группу по индексу (должен вызываться с блокировкой)
func (a *App) removeGroupByIndex(idx int) error {
	if idx < 0 || idx >= len(a.groups) {
		return ErrInvalidGroupIndex
	}

	group := a.groups[idx]

	// Отключаем группу перед удалением
	if err := group.Disable(); err != nil {
		log.Error().Err(err).Str("id", group.ID.String()).Msg("failed to disable group before removal")
	}

	// Удаляем из слайса
	a.groups = append(a.groups[:idx], a.groups[idx+1:]...)

	// Обновляем метрики
	a.metrics.GroupsTotal.Add(-1)
	a.metrics.RulesTotal.Add(-int64(len(group.Rules)))

	log.Info().Str("id", group.ID.String()).Msg("removed group")
	return nil
}

// ListInterfaces возвращает отфильтрованный список сетевых интерфейсов
func (a *App) ListInterfaces() ([]net.Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	if a.config.ShowAllInterfaces {
		return interfaces, nil
	}

	// Фильтруем интерфейсы
	filteredInterfaces := make([]net.Interface, 0, len(interfaces))
	for _, iface := range interfaces {
		// Пропускаем loopback и down интерфейсы
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}

		// Пропускаем point-to-point интерфейсы если не в списке исключений
		if iface.Flags&net.FlagPointToPoint == 0 || slices.Contains(constant.IgnoredInterfaces, iface.Name) {
			continue
		}

		filteredInterfaces = append(filteredInterfaces, iface)
	}

	return filteredInterfaces, nil
}

// DnsOverrider возвращает DNS overrider
func (a *App) DnsOverrider() *netfilterTools.PortRemap {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.dnsOverrider
}

// IsRunning проверяет, запущено ли приложение
func (a *App) IsRunning() bool {
	return a.enabled.Load()
}

// GetMetrics возвращает текущие метрики
func (a *App) GetMetrics() map[string]int64 {
	return map[string]int64{
		"groups_total":       a.metrics.GroupsTotal.Load(),
		"rules_total":        a.metrics.RulesTotal.Load(),
		"dns_requests_total": a.metrics.DNSRequestsTotal.Load(),
		"cache_hits":         a.metrics.CacheHits.Load(),
		"cache_misses":       a.metrics.CacheMisses.Load(),
		"errors_total":       a.metrics.Errors.Load(),
	}
}

// GetHealth возвращает состояние здоровья компонентов
func (a *App) GetHealth() map[string]HealthCheck {
	a.health.mu.RLock()
	defer a.health.mu.RUnlock()

	checks := make(map[string]HealthCheck)
	for k, v := range a.health.checks {
		checks[k] = v
	}
	return checks
}

// updateHealth обновляет состояние здоровья компонента
func (a *App) updateHealth(name string, status string, err error) {
	a.health.mu.Lock()
	defer a.health.mu.Unlock()

	a.health.checks[name] = HealthCheck{
		Name:        name,
		Status:      status,
		LastChecked: time.Now(),
		Error:       err,
	}
}

// initMetrics инициализирует систему метрик
func (a *App) initMetrics() {
	log.Info().Msg("metrics initialized")
}

// Shutdown корректно завершает работу приложения
func (a *App) Shutdown(ctx context.Context) error {
	if !a.enabled.CompareAndSwap(true, false) {
		return ErrAppNotRunning
	}

	log.Info().Msg("shutting down application")

	// Сигнализируем о завершении
	close(a.shutdownCh)

	// Создаем канал для ошибок завершения
	errCh := make(chan error, 4)

	// Параллельное отключение компонентов
	go func() {
		if err := a.ClearGroups(); err != nil {
			errCh <- fmt.Errorf("failed to clear groups: %w", err)
		} else {
			errCh <- nil
		}
	}()

	go func() {
		if a.dnsOverrider != nil {
			if err := a.dnsOverrider.Disable(); err != nil {
				errCh <- fmt.Errorf("failed to disable DNS overrider: %w", err)
			} else {
				errCh <- nil
			}
		} else {
			errCh <- nil
		}
	}()

	go func() {
		if a.nfHelper != nil {
			if err := a.nfHelper.CleanIPTables(); err != nil {
				errCh <- fmt.Errorf("failed to clean iptables: %w", err)
			} else {
				errCh <- nil
			}
		} else {
			errCh <- nil
		}
	}()

	go func() {
		if a.dnsMITM != nil {
			a.dnsMITM.Close()
			errCh <- nil
		} else {
			errCh <- nil
		}
	}()

	// Ждем завершения или таймаута
	var errors []error
	for i := 0; i < 4; i++ {
		select {
		case err := <-errCh:
			if err != nil {
				errors = append(errors, err)
			}
		case <-ctx.Done():
			return fmt.Errorf("shutdown timeout: %w", ctx.Err())
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("shutdown completed with errors: %v", errors)
	}

	log.Info().Msg("application shutdown complete")
	return nil
}