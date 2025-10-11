package main

import (
	"log"
	"todo-server/pkg/db"
	"todo-server/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal("Ошибка инициализации базы данных:", err)
	}

	defer db.Close()

	server.Run("web")
}
