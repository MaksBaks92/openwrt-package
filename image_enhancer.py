#!/usr/bin/env python3
"""
Image Quality Enhancer - Улучшение качества изображений
Поддерживает различные методы улучшения: резкость, контраст, шумоподавление, увеличение разрешения
"""

import os
import sys
import argparse
from pathlib import Path
from PIL import Image, ImageFilter, ImageEnhance
import numpy as np
import cv2


class ImageEnhancer:
    """Класс для улучшения качества изображений"""
    
    def __init__(self, image_path):
        """
        Инициализация с путем к изображению
        
        Args:
            image_path: Путь к исходному изображению
        """
        self.image_path = Path(image_path)
        self.image = Image.open(image_path)
        self.cv_image = cv2.imread(str(image_path))
        self.enhanced_image = None
        
    def enhance_sharpness(self, factor=2.0):
        """
        Повышение резкости изображения
        
        Args:
            factor: Коэффициент усиления резкости (1.0 - оригинал, >1.0 - повышение)
        """
        enhancer = ImageEnhance.Sharpness(self.image)
        self.image = enhancer.enhance(factor)
        return self
    
    def enhance_contrast(self, factor=1.5):
        """
        Улучшение контрастности
        
        Args:
            factor: Коэффициент контрастности (1.0 - оригинал, >1.0 - повышение)
        """
        enhancer = ImageEnhance.Contrast(self.image)
        self.image = enhancer.enhance(factor)
        return self
    
    def enhance_brightness(self, factor=1.1):
        """
        Настройка яркости
        
        Args:
            factor: Коэффициент яркости (1.0 - оригинал, >1.0 - светлее)
        """
        enhancer = ImageEnhance.Brightness(self.image)
        self.image = enhancer.enhance(factor)
        return self
    
    def enhance_color(self, factor=1.2):
        """
        Усиление насыщенности цветов
        
        Args:
            factor: Коэффициент насыщенности (1.0 - оригинал, >1.0 - насыщеннее)
        """
        enhancer = ImageEnhance.Color(self.image)
        self.image = enhancer.enhance(factor)
        return self
    
    def denoise(self, strength=5):
        """
        Удаление шума с изображения используя OpenCV
        
        Args:
            strength: Сила шумоподавления (чем выше, тем сильнее эффект)
        """
        # Конвертируем PIL Image в numpy array для OpenCV
        img_array = np.array(self.image)
        
        # Применяем билатеральный фильтр для сохранения краев
        denoised = cv2.bilateralFilter(img_array, strength, strength * 2, strength / 2)
        
        # Конвертируем обратно в PIL Image
        self.image = Image.fromarray(denoised)
        return self
    
    def unsharp_mask(self, radius=2, percent=150, threshold=3):
        """
        Применение маски нерезкости для повышения детализации
        
        Args:
            radius: Радиус размытия
            percent: Процент усиления
            threshold: Порог применения
        """
        # Конвертируем в numpy для обработки
        img_array = np.array(self.image).astype(np.float32)
        
        # Создаем размытую версию
        blurred = cv2.GaussianBlur(img_array, (0, 0), radius)
        
        # Вычисляем маску нерезкости
        sharpened = img_array + (img_array - blurred) * (percent / 100.0)
        
        # Применяем порог
        mask = np.abs(img_array - blurred) > threshold
        sharpened = np.where(mask, sharpened, img_array)
        
        # Ограничиваем значения
        sharpened = np.clip(sharpened, 0, 255).astype(np.uint8)
        
        self.image = Image.fromarray(sharpened)
        return self
    
    def upscale(self, scale=2):
        """
        Увеличение разрешения изображения с интерполяцией
        
        Args:
            scale: Коэффициент увеличения
        """
        width, height = self.image.size
        new_size = (int(width * scale), int(height * scale))
        
        # Используем LANCZOS для лучшего качества при увеличении
        self.image = self.image.resize(new_size, Image.LANCZOS)
        return self
    
    def auto_enhance(self):
        """
        Автоматическое улучшение со сбалансированными параметрами
        """
        # Применяем последовательность улучшений
        self.denoise(strength=3)
        self.enhance_sharpness(factor=1.5)
        self.enhance_contrast(factor=1.2)
        self.enhance_brightness(factor=1.05)
        self.enhance_color(factor=1.1)
        self.unsharp_mask(radius=1, percent=100, threshold=2)
        return self
    
    def save(self, output_path=None, quality=95):
        """
        Сохранение улучшенного изображения
        
        Args:
            output_path: Путь для сохранения (если None, добавляет _enhanced к имени)
            quality: Качество сохранения для JPEG (1-100)
        """
        if output_path is None:
            # Создаем имя файла с суффиксом _enhanced
            stem = self.image_path.stem
            suffix = self.image_path.suffix
            output_path = self.image_path.parent / f"{stem}_enhanced{suffix}"
        
        # Сохраняем с высоким качеством
        if self.image.mode == 'RGBA':
            # Для PNG с альфа-каналом
            self.image.save(output_path, 'PNG', optimize=True)
        else:
            # Для JPEG и других форматов
            self.image.save(output_path, quality=quality, optimize=True)
        
        print(f"✅ Улучшенное изображение сохранено: {output_path}")
        return output_path
    
    def compare_side_by_side(self, output_path=None):
        """
        Создание изображения для сравнения до/после
        
        Args:
            output_path: Путь для сохранения сравнения
        """
        original = Image.open(self.image_path)
        enhanced = self.image
        
        # Приводим к одинаковому размеру
        width = max(original.width, enhanced.width)
        height = max(original.height, enhanced.height)
        
        # Создаем новое изображение для сравнения
        comparison = Image.new('RGB', (width * 2, height))
        
        # Вставляем оригинал слева
        comparison.paste(original, (0, 0))
        
        # Вставляем улучшенное справа
        comparison.paste(enhanced, (width, 0))
        
        if output_path is None:
            stem = self.image_path.stem
            output_path = self.image_path.parent / f"{stem}_comparison.jpg"
        
        comparison.save(output_path, quality=95)
        print(f"✅ Сравнение сохранено: {output_path}")
        return output_path


def main():
    """Основная функция для работы из командной строки"""
    parser = argparse.ArgumentParser(description='Улучшение качества изображений')
    parser.add_argument('input', help='Путь к входному изображению')
    parser.add_argument('-o', '--output', help='Путь для сохранения результата')
    parser.add_argument('-m', '--mode', default='auto', 
                       choices=['auto', 'sharp', 'contrast', 'denoise', 'upscale', 'custom'],
                       help='Режим улучшения')
    parser.add_argument('--sharpness', type=float, default=1.5, 
                       help='Коэффициент резкости (1.0 = оригинал)')
    parser.add_argument('--contrast', type=float, default=1.2,
                       help='Коэффициент контраста (1.0 = оригинал)')
    parser.add_argument('--brightness', type=float, default=1.05,
                       help='Коэффициент яркости (1.0 = оригинал)')
    parser.add_argument('--color', type=float, default=1.1,
                       help='Коэффициент насыщенности (1.0 = оригинал)')
    parser.add_argument('--scale', type=float, default=2.0,
                       help='Коэффициент увеличения для upscale режима')
    parser.add_argument('--compare', action='store_true',
                       help='Создать изображение для сравнения до/после')
    parser.add_argument('--quality', type=int, default=95,
                       help='Качество сохранения JPEG (1-100)')
    
    args = parser.parse_args()
    
    # Проверяем существование файла
    if not os.path.exists(args.input):
        print(f"❌ Ошибка: файл {args.input} не найден")
        sys.exit(1)
    
    try:
        # Создаем экземпляр улучшателя
        enhancer = ImageEnhancer(args.input)
        
        # Применяем улучшения в зависимости от режима
        if args.mode == 'auto':
            print("🔄 Применяю автоматическое улучшение...")
            enhancer.auto_enhance()
            
        elif args.mode == 'sharp':
            print("🔄 Повышаю резкость...")
            enhancer.enhance_sharpness(args.sharpness)
            enhancer.unsharp_mask()
            
        elif args.mode == 'contrast':
            print("🔄 Улучшаю контрастность...")
            enhancer.enhance_contrast(args.contrast)
            enhancer.enhance_brightness(args.brightness)
            
        elif args.mode == 'denoise':
            print("🔄 Удаляю шум...")
            enhancer.denoise(strength=7)
            enhancer.enhance_sharpness(1.2)
            
        elif args.mode == 'upscale':
            print(f"🔄 Увеличиваю разрешение в {args.scale}x...")
            enhancer.upscale(args.scale)
            enhancer.enhance_sharpness(1.3)
            
        elif args.mode == 'custom':
            print("🔄 Применяю пользовательские настройки...")
            enhancer.enhance_sharpness(args.sharpness)
            enhancer.enhance_contrast(args.contrast)
            enhancer.enhance_brightness(args.brightness)
            enhancer.enhance_color(args.color)
        
        # Сохраняем результат
        output_path = enhancer.save(args.output, quality=args.quality)
        
        # Создаем сравнение если нужно
        if args.compare:
            enhancer.compare_side_by_side()
        
        print("✨ Обработка завершена успешно!")
        
    except Exception as e:
        print(f"❌ Ошибка при обработке: {e}")
        sys.exit(1)


if __name__ == "__main__":
    main()