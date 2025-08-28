package routes

import (
	"net/http"

	"taskmanager/handlers"
	"taskmanager/utils"
)

func RegisterRoutes() {
	http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetTasks(w, r)
		case "POST":
			handlers.CreateTask(w, r)
		case "PUT":
			handlers.UpdateTask(w, r)
		case "DELETE":
			handlers.DeleteTask(w, r)
		default:
			utils.SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})
}
