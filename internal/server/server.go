package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Log  *log.Logger
	HTTP *http.Server
}

// Создаем  http-роутер, регистрируем хендлеры и возвращаем сервер
func New(logger *log.Logger) *Server {
	mux := http.NewServeMux() // http.NewServeMux() создаёт новый HTTP-роутер

	mux.HandleFunc("/", handlers.IndexHandler)        // говорит кто и когда заходит на главную страницу
	mux.HandleFunc("/upload", handlers.UploadHandler) // говорит когда обращаются к upload

	httpSrv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Создадим обьект нашего логера с сервером и HTTP-сервером
	return &Server{Log: logger, HTTP: httpSrv}
}
