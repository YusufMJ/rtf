package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"rtf/database"
	"rtf/response"
)

func AddComment(w http.ResponseWriter, r *http.Request) {
	post_id := r.FormValue("post-id")
	post_comment := r.FormValue("post-comment")

	cook, _ := r.Cookie("session_id")

	uid, err := database.GetAuthorFromSession(cook.Value)
	if err != nil {
		fmt.Println("error in grtting id for comment")
		return
	}

	username, err := database.GetUsernameFromSession(cook.Value)
	if err != nil {
		fmt.Println("error in grtting username for comment")
		return
	}

	user_id := strconv.Itoa(uid)

	var errorMsg strings.Builder

	// if !validation.IsValidPostTitle(post_id) {
	// 	errorMsg.WriteString("Post title must be 1-20 characters (only letters, numbers, spaces, and punctuation are valid) and cannot be only whitespace\n")
	// }

	// if !validation.IsValidPostContent(post_comment) {
	// 	errorMsg.WriteString("Post content must be 1-500 characters and cannot be only whitespace\n")
	// }

	if errorMsg.Len() > 0 {
		responseMessage := response.CreatePost{
			Success:      false,
			ErrorMessage: errorMsg.String(),
		}
		response.SendJSONToClient(w, responseMessage, http.StatusBadRequest)
		return
	}

	comment_id, err := database.InsertComment(post_id, post_comment, user_id)
	if err != nil {
		errorMsg.WriteString(err.Error() + "\n")
	}

	fmt.Printf("comment_id: %v\n", comment_id)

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
		ErrorMessage: "",
	}

	var msg Message
	msg.Message = true
	msg.Type = "comment"
	msg.PostID = post_id
	msg.Comment = database.Comment{
		ID:          comment_id,
		UserName:    username,
		PostComment: post_comment,
	}
	broadcast <- msg

	response.SendJSONToClient(w, responseMessage, http.StatusOK)
}
