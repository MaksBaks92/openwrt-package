#!/bin/bash

echo "================================================"
echo "       KEENBOOT INTERFACE DEMO"
echo "================================================"
echo ""
echo "🚀 Запуск локального сервера..."
echo ""
echo "Интерфейс будет доступен по адресам:"
echo ""
echo "📱 Основной интерфейс: http://localhost:8080/"
echo "🖥️  Демо-страница: http://localhost:8080/demo.html"
echo "📸 Превью: http://localhost:8080/screenshot-preview.html"
echo ""
echo "Нажмите Ctrl+C для остановки сервера"
echo "================================================"

# Проверяем наличие Python
if command -v python3 &> /dev/null; then
    python3 -m http.server 8080
elif command -v python &> /dev/null; then
    python -m http.server 8080
else
    echo "❌ Python не найден. Установите Python для запуска сервера."
    echo "Альтернатива: откройте index.html напрямую в браузере"
fi