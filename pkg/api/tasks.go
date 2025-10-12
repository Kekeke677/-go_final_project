package api

import (
	"net/http"
	"todo-server/pkg/db"
)

const TasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}

	tasks, err := db.Tasks(TasksLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	response := TasksResp{
		Tasks: tasks,
	}

	writeJSON(w, response)
}
