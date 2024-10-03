package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"rtf/database"
	"rtf/response"
	"rtf/validation"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	nickname := r.FormValue("nick-name")
	password := r.FormValue("password")
	IsRegistered := database.IsRegistered(nickname, password)

	respo := response.Login{
		Success:      true,
		IsLoggedIn:   IsRegistered,
		ErrorMessage: "",
	}

	sendJSONResponse(w, respo, http.StatusOK)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	nickname := r.FormValue("nick-name")
	firstname := r.FormValue("first-name")
	password := r.FormValue("password")
	confirmpassword := r.FormValue("confirm-password") // Added confirm password
	lastname := r.FormValue("last-name")
	email := r.FormValue("email")
	age := r.FormValue("age")
	gender := r.FormValue("gender")

	var errorMsg strings.Builder

	if !validation.IsValidNickname(nickname) {
		errorMsg.WriteString("Nickname must be 1-20 characters, only letters, numbers and underscore are allowed\n")
	}

	if !validation.IsValidName(firstname) || !validation.IsValidName(lastname) {
		errorMsg.WriteString("First name must 3-50 characters, only letters are allowed\n")
	}

	if !validation.IsValidEmail(email) {
		errorMsg.WriteString("Invalid email format\n")
	}

	if !validation.IsValidAge(age) {
		errorMsg.WriteString("Age must be in the range of 15-150\n")
	}

	if !validation.IsValidGender(gender) {
		errorMsg.WriteString("Gender must be 'male', 'female', or 'other'\n")
	}

	if password != confirmpassword {
		errorMsg.WriteString("Confirm password and password do not match\n")
	}

	if !validation.IsValidPassword(password) {
		errorMsg.WriteString("Password is weak. Please use a combination of uppercase, lowercase, numbers, and special characters #?!@$%^&*-\n")
	}

	if !database.UniqueEmail(email) {
		errorMsg.WriteString("Email is already in use\n")
	}

	if !database.UniqueNickname(nickname) {
		errorMsg.WriteString("nickname is already in use\n")
	}

	if errorMsg.Len() > 0 {
		response := response.Register{
			Success:      false,
			Nicks:        nil,
			ErrorMessage: errorMsg.String(),
		}
		sendJSONResponse(w, response, http.StatusBadRequest)
		return
	}

	database.InsertUser(nickname, firstname, lastname, email, age, gender, password)

	dataa := database.GetAllNicks()
	fmt.Printf("dataa: %v\n", dataa)

	response := response.Register{
		Success:      true,
		Nicks:        dataa,
		ErrorMessage: "",
	}

	sendJSONResponse(w, response, http.StatusOK)
}

// Helper function to send JSON responses
func sendJSONResponse(w http.ResponseWriter, response interface{}, status int) { // Changed to accept interface{}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode data as JSON", http.StatusInternalServerError)
	}
}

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
		response := response.CreatePost{
			Success:      false,
			ErrorMessage: errorMsg.String(),
		}
		sendJSONResponse(w, response, http.StatusBadRequest)
		return
	}

	database.InsertPost(post_title, post_content)

	response := response.CreatePost{
		Success:      true,
		ErrorMessage: "",
	}

	sendJSONResponse(w, response, http.StatusOK)
}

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
