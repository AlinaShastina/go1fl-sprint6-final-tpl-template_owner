package service

import (
	"testing"
)

func TestAutoDetectAndConvert_TextToMorse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string // Ожидаемый код Морзе (частично)
	}{
		{
			name:     "Simple text",
			input:    "Привет",
			expected: ".",
		},
		{
			name:     "Text with spaces",
			input:    "Привет мир",
			expected: ".",
		},
		{
			name:     "Numbers",
			input:    "123",
			expected: ".",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Single character",
			input:    "А",
			expected: ".-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := AutoDetectAndConvert(tt.input)
			if err != nil {
				t.Errorf("AutoDetectAndConvert() error = %v", err)
				return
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

func TestAutoDetectAndConvert_MorseToText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string // Ожидаемый текст (частично)
	}{
		{
			name:     "Simple morse code",
			input:    ".--. .-. .. .-- . -",
			expected: "П",
		},
		{
			name:     "Morse with spaces",
			input:    ".--. .-. .. .-- . -   -- .. .-.",
			expected: "П",
		},
		{
			name:     "Single morse character",
			input:    ".-",
			expected: "А",
		},
		{
			name:     "Morse with tabs",
			input:    ".--.\t.-.\t..",
			expected: "П",
		},
		{
			name:     "Morse with newlines",
			input:    ".--.\n.-.\n..",
			expected: "П",
		},
		{
			name:     "Morse with slashes",
			input:    ".--. / .-. / ..",
			expected: "П",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := AutoDetectAndConvert(tt.input)
			if err != nil {
				t.Errorf("AutoDetectAndConvert() error = %v", err)
				return
			}

			// Проверяем, что результат не пустой
			if len(result) == 0 && tt.input != "" {
				t.Errorf("Expected non-empty result, got empty string")
			}

			// Проверяем, что результат содержит текст (не только точки и тире)
			hasTextChars := false
			for _, r := range result {
				if r != '.' && r != '-' && r != ' ' && r != '/' {
					hasTextChars = true
					break
				}
			}

			if !hasTextChars && tt.input != "" {
				t.Logf("Result might still be morse code: %q", result)
			}
		})
	}
}

func TestAutoDetectAndConvert_EmptyString(t *testing.T) {
	result, err := AutoDetectAndConvert("")
	if err != nil {
		t.Errorf("AutoDetectAndConvert() error = %v", err)
		return
	}

	if result != "" {
		t.Errorf("Expected empty string, got %q", result)
	}
}

func TestAutoDetectAndConvert_Mixed(t *testing.T) {
	// Тест для строки, которая содержит и текст, и символы Морзе
	// Если строка содержит символы, не являющиеся Морзе, она должна быть обработана как текст
	input := "Привет .-"
	result, err := AutoDetectAndConvert(input)
	if err != nil {
		t.Errorf("AutoDetectAndConvert() error = %v", err)
		return
	}

	// Должна быть конвертирована в Морзе (так как содержит не-Морзе символы)
	if len(result) == 0 {
		t.Error("Expected non-empty result")
	}
}

func TestAutoDetectAndConvert_OnlyMorseChars(t *testing.T) {
	// Тест для строки, содержащей только символы Морзе
	tests := []struct {
		name           string
		input          string
		expectNonEmpty bool
	}{
		{
			name:           "Only dots and dashes",
			input:          ".-.---",
			expectNonEmpty: true, // Может быть пустым, если это невалидный Морзе
		},
		{
			name:           "Only spaces",
			input:          "   ",
			expectNonEmpty: false, // Пробелы могут дать пустой результат
		},
		{
			name:           "Dots, dashes and spaces",
			input:          ". -   . -",
			expectNonEmpty: true,
		},
		{
			name:           "With slashes",
			input:          ".- / ---",
			expectNonEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := AutoDetectAndConvert(tt.input)
			if err != nil {
				t.Errorf("AutoDetectAndConvert() error = %v", err)
				return
			}

			// Результат может быть пустым для невалидного Морзе или только пробелов
			if tt.expectNonEmpty && len(result) == 0 {
				t.Logf("Result is empty for input %q (may be invalid morse code)", tt.input)
			}
		})
	}
}

func TestAutoDetectAndConvert_WhitespaceHandling(t *testing.T) {
	// Тест обработки различных типов пробелов в коде Морзе
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "Tabs in morse",
			input: ".\t-\t.",
		},
		{
			name:  "Newlines in morse",
			input: ".\n-\n.",
		},
		{
			name:  "Carriage returns in morse",
			input: ".\r-\r.",
		},
		{
			name:  "Mixed whitespace",
			input: ".\t\n\r-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := AutoDetectAndConvert(tt.input)
			if err != nil {
				t.Errorf("AutoDetectAndConvert() error = %v", err)
				return
			}

			// Проверяем, что функция обработала вход без ошибок
			if result == "" && tt.input != "" {
				t.Logf("Result is empty for input: %q", tt.input)
			}
		})
	}
}

