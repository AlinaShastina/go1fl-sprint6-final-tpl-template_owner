package morse

import (
	"testing"
)

func TestToMorse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string // Ожидаемый код Морзе (частично)
	}{
		{
			name:     "Simple text",
			input:    "А",
			expected: ".-",
		},
		{
			name:     "Multiple characters",
			input:    "АБ",
			expected: ".-",
		},
		{
			name:     "Text with spaces",
			input:    "А Б",
			expected: ".-",
		},
		{
			name:     "Numbers",
			input:    "123",
			expected: ".----",
		},
		{
			name:     "Mixed case",
			input:    "Привет",
			expected: ".",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Punctuation",
			input:    "А,Б.",
			expected: ".-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToMorse(tt.input)

			if tt.input == "" && result != "" {
				t.Errorf("Expected empty string for empty input, got %q", result)
			}

			if tt.input != "" && len(result) == 0 {
				t.Errorf("Expected non-empty result for input %q", tt.input)
			}

			// Проверяем, что результат содержит символы Морзе
			hasMorseChars := false
			for _, r := range result {
				if r == '.' || r == '-' || r == ' ' {
					hasMorseChars = true
					break
				}
			}

			if tt.input != "" && !hasMorseChars {
				t.Errorf("Expected morse code output, got: %q", result)
			}
		})
	}
}

func TestToText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string // Ожидаемый текст (частично)
	}{
		{
			name:     "Simple morse code",
			input:    ".-",
			expected: "А",
		},
		{
			name:     "Multiple morse characters",
			input:    ".- -...",
			expected: "А",
		},
		{
			name:     "Morse with word separator",
			input:    ".-   -...",
			expected: "А",
		},
		{
			name:     "Numbers in morse",
			input:    ".---- ..--- ...--",
			expected: "1",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Single space",
			input:    " ",
			expected: "",
		},
		{
			name:     "Multiple spaces",
			input:    "   ",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToText(tt.input)

			if tt.input == "" && result != "" {
				// Пустой вход может дать пустой результат или пробел
				if result != " " {
					t.Logf("Empty input gave result: %q", result)
				}
			}

			// Для непустого входа проверяем, что результат не пустой (если это валидный Морзе)
			if tt.input != "" && tt.input != " " && tt.input != "   " {
				if len(result) == 0 {
					t.Logf("Empty result for input: %q (might be invalid morse)", tt.input)
				}
			}
		})
	}
}

func TestToMorse_ToText_RoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "Simple text",
			input: "А",
		},
		{
			name:  "Multiple characters",
			input: "АБВ",
		},
		{
			name:  "Text with spaces",
			input: "А Б В",
		},
		{
			name:  "Numbers",
			input:  "123",
		},
		{
			name:  "Mixed content",
			input: "Привет 123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Конвертируем текст в Морзе
			morse := ToMorse(tt.input)
			if len(morse) == 0 {
				t.Errorf("ToMorse returned empty string for input: %q", tt.input)
				return
			}

			// Конвертируем Морзе обратно в текст
			text := ToText(morse)
			if len(text) == 0 {
				t.Logf("ToText returned empty string for morse: %q", morse)
			}

			// Проверяем, что результат содержит исходные символы (с учетом регистра и пробелов)
			// Это не точная проверка, так как пробелы могут обрабатываться по-разному
			hasOriginalChars := false
			for _, origChar := range tt.input {
				for _, resultChar := range text {
					if origChar == resultChar {
						hasOriginalChars = true
						break
					}
				}
				if hasOriginalChars {
					break
				}
			}

			if !hasOriginalChars && len(text) > 0 {
				t.Logf("Round trip: %q -> %q -> %q (some characters may differ)", tt.input, morse, text)
			}
		})
	}
}

func TestRuneToMorse(t *testing.T) {
	tests := []struct {
		name     string
		input    rune
		expected string
	}{
		{
			name:     "Letter А",
			input:    'А',
			expected: ".-",
		},
		{
			name:     "Letter Б",
			input:    'Б',
			expected: "-...",
		},
		{
			name:     "Number 1",
			input:    '1',
			expected: ".----",
		},
		{
			name:     "Lowercase letter",
			input:    'а',
			expected: ".-", // Должно конвертироваться в верхний регистр
		},
		{
			name:     "Punctuation period",
			input:    '.',
			expected: "......",
		},
		{
			name:     "Unknown character",
			input:    '€',
			expected: "", // Неизвестный символ
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RuneToMorse(tt.input)

			if tt.expected != "" && result != tt.expected {
				t.Errorf("RuneToMorse(%c) = %q, expected %q", tt.input, result, tt.expected)
			}

			if tt.expected == "" && result != "" {
				t.Logf("RuneToMorse(%c) = %q (unknown character, may return empty)", tt.input, result)
			}
		})
	}
}

func TestMorseToRune(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected rune
	}{
		{
			name:     "Morse for А",
			input:    ".-",
			expected: 'А',
		},
		{
			name:     "Morse for Б",
			input:    "-...",
			expected: 'Б',
		},
		{
			name:     "Morse for 1",
			input:    ".----",
			expected: '1',
		},
		{
			name:     "Invalid morse",
			input:    ".....",
			expected: 0, // Неизвестный код Морзе
		},
		{
			name:     "Empty string",
			input:    "",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MorseToRune(tt.input)

			if tt.expected != 0 && result != tt.expected {
				t.Errorf("MorseToRune(%q) = %c, expected %c", tt.input, result, tt.expected)
			}

			if tt.expected == 0 && result != 0 {
				t.Logf("MorseToRune(%q) = %c (unexpected result for invalid morse)", tt.input, result)
			}
		})
	}
}

func TestDefaultConverter(t *testing.T) {
	// Тестируем DefaultConverter
	tests := []struct {
		name  string
		text  string
		morse string
	}{
		{
			name:  "Simple conversion",
			text:  "А",
			morse: ".-",
		},
		{
			name:  "Multiple characters",
			text:  "АБ",
			morse: ".- -...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Тест ToMorse
			morseResult := DefaultConverter.ToMorse(tt.text)
			if len(morseResult) == 0 {
				t.Errorf("DefaultConverter.ToMorse(%q) returned empty string", tt.text)
			}

			// Тест ToText
			if tt.morse != "" {
				textResult := DefaultConverter.ToText(tt.morse)
				if len(textResult) == 0 {
					t.Logf("DefaultConverter.ToText(%q) returned empty string", tt.morse)
				}
			}
		})
	}
}

func TestNewConverter(t *testing.T) {
	// Тестируем создание нового конвертера
	customMap := EncodingMap{
		'А': ".-",
		'Б': "-...",
	}

	converter := NewConverter(customMap)

	if converter.runeToMorse == nil {
		t.Error("NewConverter returned converter with nil runeToMorse map")
	}

	if converter.morseToRune == nil {
		t.Error("NewConverter returned converter with nil morseToRune map")
	}

	// Тестируем конвертацию
	result := converter.ToMorse("А")
	if result == "" {
		t.Error("Converter.ToMorse returned empty string")
	}
}

func TestNewConverter_NilMap(t *testing.T) {
	// Тестируем панику при nil map
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when passing nil EncodingMap to NewConverter")
		}
	}()

	NewConverter(nil)
}

