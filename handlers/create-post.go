package handlers

import (
	"net/http"
	"strings"
	"time"

	"rtf/database"
	"rtf/response"
	"rtf/validation"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	post_title := strings.TrimSpace(r.FormValue("post-title"))
	post_content := strings.TrimSpace(r.FormValue("post-content"))
	post_category := r.Form["category"]

	var errorMsg strings.Builder

	if !validation.IsValidPostTitle(post_title) {
		errorMsg.WriteString("Post title must be 1-20 characters (only letters, numbers, spaces, and punctuation are valid) and cannot be only whitespace\n")
	}

	if !validation.IsValidPostContent(post_content) {
		errorMsg.WriteString("Post content must be 1-500 characters and cannot be only whitespace\n")
	}

	if !validation.IsValidCategories(post_category) {
		errorMsg.WriteString("Post category either empty or not valid\n")
	}

	if errorMsg.Len() > 0 {
		responseMessage := response.CreatePost{
			Success:      false,
			ErrorMessage: errorMsg.String(),
		}
		response.SendJSONToClient(w, responseMessage, http.StatusBadRequest)
		return
	}

	cook, err := r.Cookie("session_id")
	if err != nil {
		errorMsg.WriteString(err.Error() + "\n")
	}

	userid, err := database.GetAuthorFromSession(cook.Value)
	if err != nil {
		errorMsg.WriteString(err.Error() + "\n")
	}

	post_id, err := database.InsertPost(userid, post_title, post_content, time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		errorMsg.WriteString(err.Error() + "\n")
	}
	err2 := database.InsertCategory(post_id, post_category)
	if err2 != nil {
		errorMsg.WriteString(err2.Error() + "\n")
	}

	if errorMsg.Len() > 0 {
		responseMessage := response.CreatePost{
			Success:      false,
			ErrorMessage: errorMsg.String(),
		}
		response.SendJSONToClient(w, responseMessage, http.StatusBadRequest)
		return
	}

	responseMessage := response.CreatePost{
		Success:      true,
		PostId:       post_id,
		ErrorMessage: "",
	}

	var msg Message
	msg.Message = true
	msg.Type = "post"
	msg.Post = database.Post{
		ID:          post_id,
		PostTitle:   post_title,
		PostContent: post_content,
	}
	broadcast <- msg

	response.SendJSONToClient(w, responseMessage, http.StatusOK)
}
