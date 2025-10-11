// Ждём загрузки DOM
document.addEventListener('DOMContentLoaded', function() {
    // Инициализация
    initNavigation();
    initAnimations();
    initDeviceInfo();
});

// Обработка навигации
function initNavigation() {
    const navItems = document.querySelectorAll('.nav-item');
    const sections = {
        '#info': {
            title: 'Информация об устройстве',
            description: 'Здесь отображается подробная информация о технических характеристиках устройства, а также дата сборки загрузчика и модель роутера, для которого он предназначен.',
            content: 'info'
        },
        '#update': {
            title: 'Обновление прошивки',
            description: 'Проверка и установка обновлений для вашего устройства. Поддерживайте прошивку в актуальном состоянии для лучшей производительности и безопасности.',
            content: 'update'
        },
        '#environment': {
            title: 'Окружение',
            description: 'Настройки сетевого окружения, параметры подключения и диагностика сети.',
            content: 'environment'
        },
        '#reset': {
            title: 'Сброс настроек',
            description: 'Восстановление заводских настроек устройства. Внимание: все пользовательские настройки будут удалены.',
            content: 'reset'
        },
        '#mac': {
            title: 'MAC-адрес',
            description: 'Управление MAC-адресами устройства и настройка фильтрации по MAC-адресам.',
            content: 'mac'
        },
        '#reboot': {
            title: 'Перезагрузка',
            description: 'Перезагрузка устройства для применения настроек или устранения неполадок.',
            content: 'reboot'
        }
    };

    navItems.forEach(item => {
        item.addEventListener('click', function(e) {
            e.preventDefault();
            
            // Удаляем активный класс у всех элементов
            navItems.forEach(nav => nav.classList.remove('active'));
            
            // Добавляем активный класс текущему элементу
            this.classList.add('active');
            
            // Получаем секцию для отображения
            const href = this.getAttribute('href');
            const sectionData = sections[href];
            
            if (sectionData) {
                updateContent(sectionData);
            }
        });
    });
}

// Обновление контента
function updateContent(sectionData) {
    const infoSection = document.querySelector('.info-section');
    
    // Анимация исчезновения
    infoSection.style.opacity = '0';
    infoSection.style.transform = 'translateY(10px)';
    
    setTimeout(() => {
        // Обновляем заголовок и описание
        document.querySelector('.section-title').textContent = sectionData.title;
        document.querySelector('.section-description').textContent = sectionData.description;
        
        // Обновляем контент в зависимости от секции
        const infoGrid = document.querySelector('.info-grid');
        
        switch(sectionData.content) {
            case 'info':
                infoGrid.innerHTML = getDeviceInfoHTML();
                break;
            case 'update':
                infoGrid.innerHTML = getUpdateHTML();
                break;
            case 'environment':
                infoGrid.innerHTML = getEnvironmentHTML();
                break;
            case 'reset':
                infoGrid.innerHTML = getResetHTML();
                break;
            case 'mac':
                infoGrid.innerHTML = getMacHTML();
                break;
            case 'reboot':
                infoGrid.innerHTML = getRebootHTML();
                break;
        }
        
        // Анимация появления
        infoSection.style.opacity = '1';
        infoSection.style.transform = 'translateY(0)';
        
        // Переинициализация анимаций для новых элементов
        initInfoItemAnimations();
    }, 300);
}

// HTML контент для информации об устройстве
function getDeviceInfoHTML() {
    return `
        <div class="info-item">
            <span class="info-label">Процессор</span>
            <span class="info-value">MediaTek MT7981</span>
        </div>
        <div class="info-item">
            <span class="info-label">ОЗУ</span>
            <span class="info-value">512 MiB</span>
        </div>
        <div class="info-item">
            <span class="info-label">ПЗУ</span>
            <span class="info-value">ESMT F50L1G41LB 128 MiB</span>
        </div>
        <div class="info-item">
            <span class="info-label">MAC</span>
            <span class="info-value">UNKNOWN</span>
        </div>
        <div class="info-item">
            <span class="info-label">Модель</span>
            <span class="info-value">Cudy TR3000</span>
        </div>
        <div class="info-item">
            <span class="info-label">Дата сборки</span>
            <span class="info-value">Aug 26 2025</span>
        </div>
    `;
}

// HTML контент для обновлений
function getUpdateHTML() {
    return `
        <div class="info-item">
            <span class="info-label">Текущая версия</span>
            <span class="info-value">1.0.3</span>
        </div>
        <div class="info-item">
            <span class="info-label">Последняя версия</span>
            <span class="info-value">1.0.3</span>
        </div>
        <div class="info-item">
            <span class="info-label">Статус</span>
            <span class="info-value" style="color: #4ade80;">Актуально</span>
        </div>
        <div class="info-item">
            <span class="info-label">Последняя проверка</span>
            <span class="info-value">Сегодня, 14:23</span>
        </div>
        <div class="action-button">
            <button class="btn-primary">Проверить обновления</button>
        </div>
    `;
}

// HTML контент для окружения
function getEnvironmentHTML() {
    return `
        <div class="info-item">
            <span class="info-label">IP-адрес</span>
            <span class="info-value">192.168.1.1</span>
        </div>
        <div class="info-item">
            <span class="info-label">Маска подсети</span>
            <span class="info-value">255.255.255.0</span>
        </div>
        <div class="info-item">
            <span class="info-label">Шлюз</span>
            <span class="info-value">192.168.1.1</span>
        </div>
        <div class="info-item">
            <span class="info-label">DNS</span>
            <span class="info-value">8.8.8.8</span>
        </div>
        <div class="info-item">
            <span class="info-label">Режим работы</span>
            <span class="info-value">Роутер</span>
        </div>
        <div class="info-item">
            <span class="info-label">Время работы</span>
            <span class="info-value">2д 14ч 35м</span>
        </div>
    `;
}

// HTML контент для сброса
function getResetHTML() {
    return `
        <div class="warning-box">
            <h3>⚠️ Внимание!</h3>
            <p>Сброс настроек вернёт устройство к заводским параметрам. Все пользовательские настройки, включая настройки сети, будут удалены.</p>
            <div class="button-group">
                <button class="btn-danger">Сбросить настройки</button>
                <button class="btn-secondary">Отмена</button>
            </div>
        </div>
    `;
}

// HTML контент для MAC
function getMacHTML() {
    return `
        <div class="info-item">
            <span class="info-label">WAN MAC</span>
            <span class="info-value">00:00:00:00:00:00</span>
        </div>
        <div class="info-item">
            <span class="info-label">LAN MAC</span>
            <span class="info-value">00:00:00:00:00:01</span>
        </div>
        <div class="info-item">
            <span class="info-label">Wi-Fi 2.4GHz</span>
            <span class="info-value">00:00:00:00:00:02</span>
        </div>
        <div class="info-item">
            <span class="info-label">Wi-Fi 5GHz</span>
            <span class="info-value">00:00:00:00:00:03</span>
        </div>
        <div class="action-button">
            <button class="btn-primary">Клонировать MAC</button>
        </div>
    `;
}

// HTML контент для перезагрузки
function getRebootHTML() {
    return `
        <div class="warning-box">
            <h3>🔄 Перезагрузка устройства</h3>
            <p>Устройство будет недоступно в течение примерно 2 минут. Все активные соединения будут разорваны.</p>
            <div class="button-group">
                <button class="btn-warning">Перезагрузить</button>
                <button class="btn-secondary">Отмена</button>
            </div>
        </div>
    `;
}

// Инициализация анимаций
function initAnimations() {
    // Добавляем плавное появление элементов при загрузке
    const infoItems = document.querySelectorAll('.info-item');
    infoItems.forEach((item, index) => {
        item.style.opacity = '0';
        item.style.transform = 'translateY(20px)';
        
        setTimeout(() => {
            item.style.transition = 'all 0.5s ease';
            item.style.opacity = '1';
            item.style.transform = 'translateY(0)';
        }, index * 100);
    });
}

// Инициализация анимаций для info-item элементов
function initInfoItemAnimations() {
    const infoItems = document.querySelectorAll('.info-item');
    infoItems.forEach((item, index) => {
        item.style.opacity = '0';
        item.style.transform = 'translateY(20px)';
        
        setTimeout(() => {
            item.style.transition = 'all 0.5s ease';
            item.style.opacity = '1';
            item.style.transform = 'translateY(0)';
        }, index * 50);
    });
}

// Имитация загрузки информации об устройстве
function initDeviceInfo() {
    // Можем добавить эффект загрузки данных
    const infoValues = document.querySelectorAll('.info-value');
    
    // Имитация получения данных с устройства
    setTimeout(() => {
        infoValues.forEach(value => {
            value.classList.add('loaded');
        });
    }, 500);
}

// Добавляем стили для кнопок и дополнительных элементов
const styleSheet = document.createElement('style');
styleSheet.textContent = `
    .action-button {
        grid-column: 1 / -1;
        display: flex;
        justify-content: center;
        margin-top: 1rem;
    }
    
    .btn-primary, .btn-secondary, .btn-danger, .btn-warning {
        padding: 0.75rem 2rem;
        border: none;
        border-radius: 12px;
        font-size: 1rem;
        font-weight: 600;
        cursor: pointer;
        transition: all 0.3s ease;
    }
    
    .btn-primary {
        background: linear-gradient(135deg, #00a8ff 0%, #0080ff 100%);
        color: white;
    }
    
    .btn-primary:hover {
        transform: translateY(-2px);
        box-shadow: 0 8px 20px rgba(0, 168, 255, 0.3);
    }
    
    .btn-secondary {
        background: rgba(255, 255, 255, 0.1);
        color: white;
        border: 1px solid rgba(255, 255, 255, 0.2);
    }
    
    .btn-secondary:hover {
        background: rgba(255, 255, 255, 0.15);
    }
    
    .btn-danger {
        background: linear-gradient(135deg, #ff4444 0%, #cc0000 100%);
        color: white;
    }
    
    .btn-danger:hover {
        transform: translateY(-2px);
        box-shadow: 0 8px 20px rgba(255, 68, 68, 0.3);
    }
    
    .btn-warning {
        background: linear-gradient(135deg, #ffaa00 0%, #ff8800 100%);
        color: white;
    }
    
    .btn-warning:hover {
        transform: translateY(-2px);
        box-shadow: 0 8px 20px rgba(255, 170, 0, 0.3);
    }
    
    .warning-box {
        grid-column: 1 / -1;
        background: rgba(255, 255, 255, 0.03);
        border: 1px solid rgba(255, 255, 255, 0.08);
        border-radius: 12px;
        padding: 2rem;
        text-align: center;
    }
    
    .warning-box h3 {
        font-size: 1.5rem;
        margin-bottom: 1rem;
        color: #ffffff;
    }
    
    .warning-box p {
        color: rgba(255, 255, 255, 0.7);
        line-height: 1.6;
        margin-bottom: 2rem;
        max-width: 500px;
        margin-left: auto;
        margin-right: auto;
    }
    
    .button-group {
        display: flex;
        gap: 1rem;
        justify-content: center;
    }
    
    .info-value.loaded {
        animation: fadeInValue 0.5s ease;
    }
    
    @keyframes fadeInValue {
        from {
            opacity: 0;
            transform: translateX(10px);
        }
        to {
            opacity: 1;
            transform: translateX(0);
        }
    }
`;

document.head.appendChild(styleSheet);