package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// AutoDetectAndConvert угадывает, что мы ей передали - обычный текст или Морзе
// Текст → код Морзе, код Морзе → текст (пример логики)
// Угадывает, что мы дали, и делает обратное преобразование
func AutoDetectAndConvert(data string) (string, error) {
	// Допустимые символы для кода Морзе
	allowedMorseChars := map[rune]bool{ // создаем мапу для быстрой проверки символов
		'.': true,
		'-': true,
		' ': true,
		'/': true,
	}

	// Проверим, все ли символы допустимы в коде Морзе
	isMorse := true
	for _, r := range data {
		if !allowedMorseChars[r] && r != '\t' && r != '\n' && r != '\r' {
			isMorse = false // нашли недопустимый символ в коде Морза
			break           // прервем цикл - смысла проверять нет
		}
	}

	if isMorse {
		// Если определим как код Морзе - конвертируем в текст
		// Заменим все табуляции на обычный текст
		normalized := strings.ReplaceAll(data, "\t", " ")
		normalized = strings.ReplaceAll(normalized, "\n", " ")
		normalized = strings.ReplaceAll(normalized, "\r", " ")

		// Вызовим функцию ToText из пакета morse для конвертации
		// Возвратим результат и nil (отсутствие ошибки)
		return morse.ToText(normalized), nil
	}

	// Если это не код Морзе, а значит это обычный текст
	// Конвертируем текст в код Морзе с помощью функции ToMorse
	// Возвращаем результат и nil (отсутствие ошибки)
	return morse.ToMorse(data), nil
}
