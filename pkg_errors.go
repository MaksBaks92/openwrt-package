// Package errors предоставляет улучшенную систему обработки ошибок
package errors

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"
)

// ErrorCode представляет код ошибки для категоризации
type ErrorCode string

const (
	// Системные ошибки
	CodeInternal      ErrorCode = "INTERNAL_ERROR"
	CodeConfig        ErrorCode = "CONFIG_ERROR"
	CodeStartup       ErrorCode = "STARTUP_ERROR"
	CodeShutdown      ErrorCode = "SHUTDOWN_ERROR"
	CodeDependency    ErrorCode = "DEPENDENCY_ERROR"
	
	// Ошибки валидации
	CodeValidation    ErrorCode = "VALIDATION_ERROR"
	CodeInvalidInput  ErrorCode = "INVALID_INPUT"
	CodeMissingField  ErrorCode = "MISSING_FIELD"
	CodeInvalidFormat ErrorCode = "INVALID_FORMAT"
	
	// Ошибки ресурсов
	CodeNotFound      ErrorCode = "NOT_FOUND"
	CodeAlreadyExists ErrorCode = "ALREADY_EXISTS"
	CodeConflict      ErrorCode = "CONFLICT"
	CodeLimitExceeded ErrorCode = "LIMIT_EXCEEDED"
	
	// Ошибки безопасности
	CodeUnauthorized  ErrorCode = "UNAUTHORIZED"
	CodeForbidden     ErrorCode = "FORBIDDEN"
	CodeRateLimit     ErrorCode = "RATE_LIMIT"
	
	// Сетевые ошибки
	CodeNetwork       ErrorCode = "NETWORK_ERROR"
	CodeTimeout       ErrorCode = "TIMEOUT"
	CodeDNS           ErrorCode = "DNS_ERROR"
	CodeIPTables      ErrorCode = "IPTABLES_ERROR"
)

// Severity представляет уровень серьезности ошибки
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityError    Severity = "error"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// AppError представляет структурированную ошибку приложения
type AppError struct {
	Code      ErrorCode              `json:"code"`
	Message   string                 `json:"message"`
	Severity  Severity               `json:"severity"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Cause     error                  `json:"-"`
	Stack     string                 `json:"-"`
	Timestamp time.Time              `json:"timestamp"`
	RequestID string                 `json:"request_id,omitempty"`
}

// New создает новую ошибку приложения
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:      code,
		Message:   message,
		Severity:  SeverityError,
		Details:   make(map[string]interface{}),
		Stack:     captureStack(3),
		Timestamp: time.Now(),
	}
}

// Newf создает новую ошибку с форматированным сообщением
func Newf(code ErrorCode, format string, args ...interface{}) *AppError {
	return New(code, fmt.Sprintf(format, args...))
}

// Wrap оборачивает существующую ошибку
func Wrap(err error, code ErrorCode, message string) *AppError {
	if err == nil {
		return nil
	}
	
	appErr := New(code, message)
	appErr.Cause = err
	
	// Если оборачиваем другую AppError, наследуем некоторые поля
	if ae, ok := err.(*AppError); ok {
		// Копируем детали из исходной ошибки
		for k, v := range ae.Details {
			appErr.Details[k] = v
		}
		// Используем более серьезный уровень
		if ae.Severity == SeverityCritical {
			appErr.Severity = SeverityCritical
		}
	}
	
	return appErr
}

// Wrapf оборачивает ошибку с форматированным сообщением
func Wrapf(err error, code ErrorCode, format string, args ...interface{}) *AppError {
	return Wrap(err, code, fmt.Sprintf(format, args...))
}

// WithSeverity устанавливает уровень серьезности
func (e *AppError) WithSeverity(severity Severity) *AppError {
	e.Severity = severity
	return e
}

// WithDetails добавляет детали к ошибке
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithRequestID добавляет ID запроса
func (e *AppError) WithRequestID(requestID string) *AppError {
	e.RequestID = requestID
	return e
}

// Error реализует интерфейс error
func (e *AppError) Error() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[%s] %s", e.Code, e.Message))
	
	if e.Cause != nil {
		sb.WriteString(fmt.Sprintf(": %v", e.Cause))
	}
	
	if len(e.Details) > 0 {
		sb.WriteString(" | Details: ")
		details, _ := json.Marshal(e.Details)
		sb.Write(details)
	}
	
	return sb.String()
}

// Unwrap возвращает обернутую ошибку
func (e *AppError) Unwrap() error {
	return e.Cause
}

// Is проверяет, соответствует ли ошибка заданному коду
func (e *AppError) Is(code ErrorCode) bool {
	return e.Code == code
}

// HasCode проверяет, содержит ли цепочка ошибок указанный код
func HasCode(err error, code ErrorCode) bool {
	if err == nil {
		return false
	}
	
	var appErr *AppError
	if As(err, &appErr) {
		return appErr.Code == code
	}
	
	return false
}

// As пытается привести ошибку к AppError
func As(err error, target **AppError) bool {
	if err == nil {
		return false
	}
	
	if ae, ok := err.(*AppError); ok {
		*target = ae
		return true
	}
	
	// Рекурсивно проверяем обернутые ошибки
	if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
		return As(unwrapper.Unwrap(), target)
	}
	
	return false
}

// GetSeverity возвращает уровень серьезности ошибки
func GetSeverity(err error) Severity {
	var appErr *AppError
	if As(err, &appErr) {
		return appErr.Severity
	}
	return SeverityError
}

// ToJSON конвертирует ошибку в JSON
func (e *AppError) ToJSON() ([]byte, error) {
	type jsonError struct {
		Code      string                 `json:"code"`
		Message   string                 `json:"message"`
		Severity  string                 `json:"severity"`
		Details   map[string]interface{} `json:"details,omitempty"`
		Timestamp string                 `json:"timestamp"`
		RequestID string                 `json:"request_id,omitempty"`
	}
	
	je := jsonError{
		Code:      string(e.Code),
		Message:   e.Message,
		Severity:  string(e.Severity),
		Details:   e.Details,
		Timestamp: e.Timestamp.Format(time.RFC3339),
		RequestID: e.RequestID,
	}
	
	return json.Marshal(je)
}

// HTTPStatus возвращает соответствующий HTTP статус код
func (e *AppError) HTTPStatus() int {
	switch e.Code {
	case CodeValidation, CodeInvalidInput, CodeMissingField, CodeInvalidFormat:
		return 400 // Bad Request
	case CodeUnauthorized:
		return 401 // Unauthorized
	case CodeForbidden:
		return 403 // Forbidden
	case CodeNotFound:
		return 404 // Not Found
	case CodeConflict, CodeAlreadyExists:
		return 409 // Conflict
	case CodeRateLimit:
		return 429 // Too Many Requests
	case CodeLimitExceeded:
		return 413 // Payload Too Large
	case CodeTimeout:
		return 504 // Gateway Timeout
	case CodeInternal, CodeConfig, CodeStartup, CodeShutdown, CodeDependency:
		return 500 // Internal Server Error
	default:
		return 500
	}
}

// captureStack захватывает стек вызовов
func captureStack(skip int) string {
	const maxDepth = 32
	var pcs [maxDepth]uintptr
	n := runtime.Callers(skip, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	
	var sb strings.Builder
	for {
		frame, more := frames.Next()
		sb.WriteString(fmt.Sprintf("%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line))
		if !more {
			break
		}
	}
	
	return sb.String()
}

// ErrorHandler предоставляет централизованную обработку ошибок
type ErrorHandler struct {
	logger      Logger
	metrics     Metrics
	alerter     Alerter
	fallbackFn  func(error)
}

// Logger интерфейс для логирования
type Logger interface {
	Error(err error, msg string, keysAndValues ...interface{})
	Warn(err error, msg string, keysAndValues ...interface{})
	Info(msg string, keysAndValues ...interface{})
}

// Metrics интерфейс для метрик
type Metrics interface {
	IncrementErrorCount(code string, severity string)
}

// Alerter интерфейс для отправки алертов
type Alerter interface {
	SendAlert(severity Severity, message string, details map[string]interface{})
}

// NewErrorHandler создает новый обработчик ошибок
func NewErrorHandler(logger Logger, metrics Metrics, alerter Alerter) *ErrorHandler {
	return &ErrorHandler{
		logger:  logger,
		metrics: metrics,
		alerter: alerter,
	}
}

// Handle обрабатывает ошибку согласно её типу и серьезности
func (h *ErrorHandler) Handle(err error, context string) {
	if err == nil {
		return
	}
	
	var appErr *AppError
	if !As(err, &appErr) {
		// Оборачиваем обычную ошибку
		appErr = Wrap(err, CodeInternal, "unexpected error")
	}
	
	// Логируем ошибку
	switch appErr.Severity {
	case SeverityCritical:
		h.logger.Error(appErr, context, "severity", "critical", "code", appErr.Code)
		// Отправляем алерт для критических ошибок
		if h.alerter != nil {
			h.alerter.SendAlert(SeverityCritical, appErr.Message, appErr.Details)
		}
	case SeverityError:
		h.logger.Error(appErr, context, "code", appErr.Code)
	case SeverityWarning:
		h.logger.Warn(appErr, context, "code", appErr.Code)
	case SeverityInfo:
		h.logger.Info(context, "code", appErr.Code, "message", appErr.Message)
	}
	
	// Обновляем метрики
	if h.metrics != nil {
		h.metrics.IncrementErrorCount(string(appErr.Code), string(appErr.Severity))
	}
	
	// Вызываем fallback функцию если определена
	if h.fallbackFn != nil {
		h.fallbackFn(appErr)
	}
}

// SetFallback устанавливает fallback функцию
func (h *ErrorHandler) SetFallback(fn func(error)) {
	h.fallbackFn = fn
}

// RecoverPanic восстанавливается после паники и возвращает ошибку
func RecoverPanic() error {
	if r := recover(); r != nil {
		err := Newf(CodeInternal, "panic recovered: %v", r).
			WithSeverity(SeverityCritical).
			WithDetails("panic", r).
			WithDetails("stack", string(debug.Stack()))
		return err
	}
	return nil
}

// Batch представляет коллекцию ошибок
type Batch struct {
	errors []error
}

// NewBatch создает новую коллекцию ошибок
func NewBatch() *Batch {
	return &Batch{
		errors: make([]error, 0),
	}
}

// Add добавляет ошибку в коллекцию
func (b *Batch) Add(err error) {
	if err != nil {
		b.errors = append(b.errors, err)
	}
}

// HasErrors проверяет наличие ошибок
func (b *Batch) HasErrors() bool {
	return len(b.errors) > 0
}

// Error возвращает объединенное сообщение об ошибках
func (b *Batch) Error() string {
	if len(b.errors) == 0 {
		return ""
	}
	
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d error(s) occurred:\n", len(b.errors)))
	for i, err := range b.errors {
		sb.WriteString(fmt.Sprintf("  [%d]: %v\n", i+1, err))
	}
	return sb.String()
}

// First возвращает первую ошибку
func (b *Batch) First() error {
	if len(b.errors) > 0 {
		return b.errors[0]
	}
	return nil
}

// All возвращает все ошибки
func (b *Batch) All() []error {
	return append([]error{}, b.errors...)
}