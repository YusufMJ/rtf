package handlers

import (
	"encoding/json"
	"net/http"

	"rtf/database"
)

func GetComments(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("post_id")

	comment, err := database.GetComments(id)

	// if len(comment.PostComment) == 0 {
	// 	http.Error(w, "post not found", http.StatusBadRequest)
	// 	return
	// }
	if err != nil {
		http.Error(w, "Failed to fetch comment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(comment); err != nil {
		http.Error(w, "Failed to encode comments as JSON", http.StatusInternalServerError)
	}
}
