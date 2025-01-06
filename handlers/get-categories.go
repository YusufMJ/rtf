package handlers

import (
	"encoding/json"
	"net/http"
	"rtf/database"
)

func GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := database.GetCategories()
	if err != nil {
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(categories); err != nil {
		http.Error(w, "Failed to encode categories as JSON", http.StatusInternalServerError)
	}
}
