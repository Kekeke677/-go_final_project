package server

import (
	"fmt"
	"log"
	"net/http"
	"todo-server/pkg/api"
)

func Run(webDir string) {
	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Сервер запущен на порту 7540, обслуживает файлы из директории: %s", webDir)
	log.Println("Доступен по адресу: http://localhost:7540")

	if err := http.ListenAndServe(":7540", nil); err != nil {
		log.Fatal(fmt.Errorf("ошибка запуска сервера: %w", err))
	}
}
