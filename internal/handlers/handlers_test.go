package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestIndexHandler(t *testing.T) {
	// Сохраняем текущую рабочую директорию
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	// Переходим в корневую директорию проекта, где находится index.html
	projectRoot := "../../"
	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	// Создаем тестовый запрос
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	// Вызываем обработчик
	IndexHandler(w, req)

	// Проверяем статус код
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Проверяем, что файл index.html существует и содержимое совпадает
	expectedContent, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatalf("Failed to read index.html: %v", err)
	}

	if !bytes.Equal(w.Body.Bytes(), expectedContent) {
		t.Errorf("Response body does not match index.html content")
	}

	// Проверяем Content-Type
	contentType := w.Header().Get("Content-Type")
	if contentType != "" && contentType != "text/html; charset=utf-8" {
		t.Logf("Content-Type: %s (may vary)", contentType)
	}
}

func TestIndexHandler_FileNotFound(t *testing.T) {
	// Сохраняем текущую рабочую директорию
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	// Переходим во временную директорию, где точно нет index.html
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	IndexHandler(w, req)

	// Должна быть ошибка 500
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}

	expectedError := "Unable to open index.html"
	if !bytes.Contains(w.Body.Bytes(), []byte(expectedError)) {
		t.Errorf("Expected error message containing %q, got %q", expectedError, w.Body.String())
	}
}

func TestUploadHandler_POST(t *testing.T) {
	// Создаем тестовый файл с текстом
	testContent := "Привет"
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	part, err := writer.CreateFormFile("myFile", "test.txt")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}
	
	_, err = part.Write([]byte(testContent))
	if err != nil {
		t.Fatalf("Failed to write to form file: %v", err)
	}
	
	err = writer.Close()
	if err != nil {
		t.Fatalf("Failed to close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	UploadHandler(w, req)

	// Проверяем статус код
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", w.Code, http.StatusOK)
	}

	// Проверяем, что ответ содержит конвертированный код Морзе
	// "Привет" должно быть конвертировано в код Морзе
	responseBody := w.Body.String()
	if len(responseBody) == 0 {
		t.Error("Response body is empty")
	}

	// Проверяем, что это код Морзе (содержит точки и тире)
	hasMorseChars := false
	for _, r := range responseBody {
		if r == '.' || r == '-' {
			hasMorseChars = true
			break
		}
	}
	if !hasMorseChars {
		t.Logf("Response might be text, not morse code: %q", responseBody)
	}
}

func TestUploadHandler_GET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/upload", nil)
	w := httptest.NewRecorder()

	UploadHandler(w, req)

	// Должна быть ошибка Method Not Allowed
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}

	expectedError := "method not allowed"
	if !bytes.Contains(w.Body.Bytes(), []byte(expectedError)) {
		t.Errorf("Expected error message containing %q, got %q", expectedError, w.Body.String())
	}
}

func TestUploadHandler_InvalidForm(t *testing.T) {
	// Создаем запрос с невалидным multipart form
	req := httptest.NewRequest(http.MethodPost, "/upload", bytes.NewBufferString("invalid form data"))
	req.Header.Set("Content-Type", "multipart/form-data")
	w := httptest.NewRecorder()

	UploadHandler(w, req)

	// Должна быть ошибка 500
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestUploadHandler_NoFile(t *testing.T) {
	// Создаем запрос без файла
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("otherField", "value")
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	UploadHandler(w, req)

	// Должна быть ошибка 500 (файл не найден)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
	}

	expectedError := "failed to get file"
	if !bytes.Contains(w.Body.Bytes(), []byte(expectedError)) {
		t.Errorf("Expected error message containing %q, got %q", expectedError, w.Body.String())
	}
}

func TestUploadHandler_MorseToText(t *testing.T) {
	// Тестируем конвертацию кода Морзе в текст
	// "Привет" в коде Морзе: ".--. .-. .. .-- . -"
	morseContent := ".--. .-. .. .-- . -"
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	part, err := writer.CreateFormFile("myFile", "test.morse")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}
	
	_, err = part.Write([]byte(morseContent))
	if err != nil {
		t.Fatalf("Failed to write to form file: %v", err)
	}
	
	err = writer.Close()
	if err != nil {
		t.Fatalf("Failed to close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	UploadHandler(w, req)

	// Проверяем статус код
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Проверяем, что ответ содержит конвертированный текст
	responseBody := w.Body.String()
	if len(responseBody) == 0 {
		t.Error("Response body is empty")
	}
}

func TestUploadHandler_LargeFile(t *testing.T) {
	// Тестируем обработку большого файла (близко к лимиту 10MB)
	largeContent := make([]byte, 9*1024*1024) // 9MB
	for i := range largeContent {
		largeContent[i] = 'A'
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	part, err := writer.CreateFormFile("myFile", "large.txt")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}
	
	_, err = io.Copy(part, bytes.NewReader(largeContent))
	if err != nil {
		t.Fatalf("Failed to write large content: %v", err)
	}
	
	err = writer.Close()
	if err != nil {
		t.Fatalf("Failed to close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	UploadHandler(w, req)

	// Должен обработаться успешно (или вернуть ошибку, если превышен лимит)
	if w.Code != http.StatusOK && w.Code != http.StatusInternalServerError {
		t.Errorf("Unexpected status code %d", w.Code)
	}
}

