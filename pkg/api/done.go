package api

import (
	"net/http"
	"strings"
	"time"
	"todo-server/pkg/db"
)

func doneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "метод не поддерживается"})
		return
	}

	id := r.URL.Query().Get("id")
	if strings.TrimSpace(id) == "" {
		writeJSON(w, map[string]string{"error": "параметр id обязателен"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	if strings.TrimSpace(task.Repeat) == "" {
		// Если нет правила повторения, удаляем задачу
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
	} else {
		taskDate, err := time.Parse(dateFormat, task.Date)
		if err != nil {
			writeJSON(w, map[string]string{"error": "неверный формат даты в задаче"})
			return
		}

		nextDate, err := NextDate(taskDate, task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}

		if err := db.UpdateDate(nextDate, id); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJSON(w, map[string]interface{}{})
}
