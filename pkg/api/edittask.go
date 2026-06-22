package api

import (
	"encoding/json"
	"net/http"

	"final/pkg/db"
)

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		writeError(w, "id is required", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeError(w, "title is required", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]any{})
}
