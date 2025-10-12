package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	startDate, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("неверный формат даты: %w", err)
	}

	if strings.TrimSpace(repeat) == "" {
		return "", fmt.Errorf("правило повторения не может быть пустым")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("неподдерживаемый формат правила повторения")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("неподдерживаемый формат правила 'd': ожидается 'd <число>'")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("неверный интервал дней: %w", err)
		}

		if interval < 1 || interval > 400 {
			return "", fmt.Errorf("интервал дней должен быть от 1 до 400")
		}

		nextDate := startDate.AddDate(0, 0, interval)
		for !afterNow(nextDate, now) {
			nextDate = nextDate.AddDate(0, 0, interval)
		}

		return nextDate.Format(dateFormat), nil

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("неподдерживаемый формат правила 'y': не должно быть дополнительных параметров")
		}

		nextDate := startDate.AddDate(1, 0, 0)
		for !afterNow(nextDate, now) {
			nextDate = nextDate.AddDate(1, 0, 0)
		}

		return nextDate.Format(dateFormat), nil

	default:
		return "", fmt.Errorf("неподдерживаемый формат правила повторения: %s", parts[0])
	}
}

func afterNow(date, now time.Time) bool {
	if date.Year() > now.Year() {
		return true
	}
	if date.Year() == now.Year() && date.Month() > now.Month() {
		return true
	}
	if date.Year() == now.Year() && date.Month() == now.Month() && date.Day() > now.Day() {
		return true
	}
	return false
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	nowParam := r.FormValue("now")
	dateParam := r.FormValue("date")
	repeatParam := r.FormValue("repeat")

	if dateParam == "" {
		http.Error(w, "параметр date обязателен", http.StatusBadRequest)
		return
	}
	if repeatParam == "" {
		http.Error(w, "параметр repeat обязателен", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error

	if nowParam == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowParam)
		if err != nil {
			http.Error(w, "неверный формат параметра now", http.StatusBadRequest)
			return
		}
	}

	nextDate, err := NextDate(now, dateParam, repeatParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(nextDate))
}
