package handlers

import (
	"encoding/json"
	"net/http"

	"rtf/database"
)

func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := database.GetPosts()
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(posts); err != nil {
		http.Error(w, "Failed to encode posts as JSON", http.StatusInternalServerError)
	}
}

func GetPostDetailsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("post_id")

	post, err := database.GetPostById(id)
	if len(post.PostTitle) == 0 {
		http.Error(w, "post not found", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Failed to fetch post", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(post); err != nil {
		http.Error(w, "Failed to encode posts as JSON", http.StatusInternalServerError)
	}
}
