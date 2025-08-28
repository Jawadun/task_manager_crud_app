package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"taskmanager/models"
	"taskmanager/utils"
)

func GetTasks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	search := strings.ToLower(query.Get("search"))
	filterStatus := strings.ToLower(query.Get("status"))

	var result []models.Task
	for _, task := range models.Tasks {
		match := true

		// Search filter
		if search != "" && !strings.Contains(strings.ToLower(task.Title), search) &&
			!strings.Contains(strings.ToLower(task.Description), search) {
			match = false
		}

		// Status filter
		if filterStatus != "" && strings.ToLower(task.Status) != filterStatus {
			match = false
		}

		if match {
			result = append(result, task)
		}
	}

	utils.SendJSON(w, http.StatusOK, result)
}

func CreateTask(w http.ResponseWriter, r *http.Request) {
	var task models.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	task.ID = models.NextID
	models.NextID++
	models.Tasks = append(models.Tasks, task)

	utils.SendJSON(w, http.StatusCreated, task)
}

func UpdateTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var updated models.Task
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	for i, task := range models.Tasks {
		if task.ID == id {
			models.Tasks[i].Title = updated.Title
			models.Tasks[i].Description = updated.Description
			models.Tasks[i].Status = updated.Status
			utils.SendJSON(w, http.StatusOK, models.Tasks[i])
			return
		}
	}

	utils.SendError(w, http.StatusNotFound, "Task not found")
}

func DeleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	for i, task := range models.Tasks {
		if task.ID == id {
			models.Tasks = append(models.Tasks[:i], models.Tasks[i+1:]...)
			utils.SendJSON(w, http.StatusOK, map[string]string{"message": "Task deleted"})
			return
		}
	}

	utils.SendError(w, http.StatusNotFound, "Task not found")
}
