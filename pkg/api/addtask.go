package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"todo-server/pkg/db"
)

func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(dateFormat)

	if strings.TrimSpace(task.Date) == "" {
		task.Date = today
		return nil
	}

	taskDate, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("неверный формат даты: %w", err)
	}

	if task.Date == today {
		return nil
	}

	if strings.TrimSpace(task.Repeat) != "" {
		if !afterNow(taskDate, now) {
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("ошибка вычисления следующей даты: %w", err)
			}
			task.Date = nextDate
		}
	} else {
		if !afterNow(taskDate, now) {
			task.Date = today
		}
	}

	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "неверный формат JSON"})
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, map[string]string{"error": "поле title обязательно для заполнения"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}
