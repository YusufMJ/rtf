package handlers

import (
	"net/http"
	"rtf/database"
	"rtf/response"
	"rtf/validation"
	"strings"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	post_title := r.FormValue("post-title")
	post_content := r.FormValue("post-content")

	var errorMsg strings.Builder

	if !validation.IsValidPostTitle(post_title) {
		errorMsg.WriteString("Post title must be 1-20 characters and cannot be only whitespace\n")
	}

	if !validation.IsValidPostContent(post_content) {
		errorMsg.WriteString("Post content must be 1-500 characters and cannot be only whitespace\n")
	}

	if errorMsg.Len() > 0 {
		responseMessage := response.CreatePost{
			Success:      false,
			ErrorMessage: errorMsg.String(),
		}
		response.SendJSONToClient(w, responseMessage, http.StatusBadRequest)
		return
	}

	database.InsertPost(post_title, post_content)

	responseMessage := response.CreatePost{
		Success:      true,
		ErrorMessage: "",
	}

	response.SendJSONToClient(w, responseMessage, http.StatusOK)
}
