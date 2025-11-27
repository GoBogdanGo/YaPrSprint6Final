package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// создаём логгер
	logger := log.New(os.Stdout, "app: ", log.LstdFlags)

	// создаём сервер через server
	srv := server.New(logger)

	// запускаем сервер
	if err := srv.Start(); err != nil {
		// если сервер упал ~~вставай!~~ — логируем и завершаем программу
		logger.Fatal(err)
	}
}
