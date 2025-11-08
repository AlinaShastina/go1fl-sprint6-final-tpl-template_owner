package main

import (
    "errors"
    "log"
    "net/http"
    "os"

    "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
    logger := log.New(os.Stdout, "morse ", log.LstdFlags|log.Lshortfile)

    srv := server.New(logger)

    if err := srv.HTTP.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        logger.Fatal(err)
    }
}
