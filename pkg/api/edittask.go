package api

import (
	"encoding/json"
	"final/pkg/db"
	"net/http"
)

func editTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}
	if task.ID == "" {
		writeJSON(w, map[string]string{
			"error": "id is required",
		})
		return
	}
	if task.Title == "" {
		writeJSON(w, map[string]string{
			"error": "title is required",
		})
		return
	}
	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}
	writeJSON(w, map[string]any{})

}
