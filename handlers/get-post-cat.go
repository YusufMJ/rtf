package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rtf/database"
)

func GetPostCategoryHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("post_id")
	fmt.Printf("id: %v\n", id)

	cats, err := database.GetPostCategory(id)
	if err != nil {
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(cats); err != nil {
		http.Error(w, "Failed to encode posts as JSON", http.StatusInternalServerError)
	}
}
