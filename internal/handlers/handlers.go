package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Возвращает HTML страницу из файла index.html
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open("index.html")
	if err != nil {
		// Возвращает ошибку 500, если файл не найден
		http.Error(w, "Unable to open index.html", http.StatusInternalServerError)
		return
	}
	// Покажем что файл закрыт
	defer file.Close()

	//Копируем содержимое файла, отправим браузеру
	_, err = io.Copy(w, file)
	if err != nil {
		// Если есть ошибка при отправке, то возращаем 500
		http.Error(w, "Error writing response", http.StatusInternalServerError)
		return
	}
}

// Орабатываем загрузку файла, определим тип содержимого

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// Проверим что метод POST -для загрузки файлов
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим метод с макси размером 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "failed to parse form", http.StatusInternalServerError)
		return
	}

	// Получим файл
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "failed to get file", http.StatusInternalServerError)
		return
	}
	// Запишем закрытие файла myFile
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}

	// Определим тип контента и конвертируем
	converted, err := service.AutoDetectAndConvert(string(data))
	if err != nil {
		http.Error(w, "conversion error", http.StatusInternalServerError)
		return
	}

	// Запишем Время + исходное расширение
	ext := filepath.Ext(header.Filename) // Тут получим расширение исходного файла
	// Создадим имя из текущего времени в безопасном формате для Windows
	// Формат: 2006-01-02_15-04-05 (год-месяц-день_час-минута-секунда)
	timeStr := time.Now().UTC().Format("2006-01-02_15-04-05")
	outName := timeStr + ext

	// Файл для сохранения результата
	out, err := os.Create(outName)
	if err != nil {
		// Выводим более детальную информацию об ошибке
		http.Error(w, "failed to create output file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer out.Close() // Закрытие файла

	// Тут запишем сконвертированные данные в файл
	if _, err := out.Write([]byte(converted)); err != nil {
		http.Error(w, "failed to write output file", http.StatusInternalServerError)
		return
	}

	// Отправим статус ОК и данные клиенту
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(converted))
}
