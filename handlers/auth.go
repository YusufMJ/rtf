package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rtf/database"
	"strconv"
	"strings"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	nickname := r.FormValue("nick-name")
	password := r.FormValue("password")
	IsRegistered := database.IsRegistered(nickname, password)

	fmt.Fprint(w, "you are registered:", IsRegistered)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	nickname := r.FormValue("nick-name")
	firstname := r.FormValue("first-name")
	password := r.FormValue("password")
	lastname := r.FormValue("last-name")
	email := r.FormValue("email")
	age := r.FormValue("age")
	gender := r.FormValue("gender")
	// confirmpassword := r.FormValue("confirm-password")

	if len(nickname) < 1 {
		http.Error(w, "nickname must be at least 1 characters", http.StatusBadRequest)
		return
	}

	if len(firstname) < 3 {
		http.Error(w, "first name must be at least 3 character", http.StatusBadRequest)
		return
	}

	if len(lastname) < 3 {
		http.Error(w, "first name must be at least 3 character", http.StatusBadRequest)
		return
	}

	if !isValidEmail(email) {
		http.Error(w, "invalid email format", http.StatusBadRequest)
		return
	}

	ageInt, err := strconv.Atoi(age)
	if err != nil || ageInt < 0 {
		http.Error(w, "age must be a valid positive integer", http.StatusBadRequest)
		return
	}

	if gender != "male" && gender != "female" && gender != "other" {
		http.Error(w, "gender must be 'male', 'female', or 'other'", http.StatusBadRequest)
		return
	}

	database.InsertUser(nickname, firstname, lastname, email, age, gender, password)

	dataa := database.GetAllNicks()
	fmt.Printf("dataa: %v\n", dataa)
	// fmt.Fprint(w, dataa)

	// Set the content type to JSON
	w.Header().Set("Content-Type", "application/json")

	// Encode the data as JSON and send it to the client
	if err := json.NewEncoder(w).Encode(dataa); err != nil {
		// Handle any errors during JSON encoding
		http.Error(w, "Failed to encode data as JSON", http.StatusInternalServerError)
		return
	}
}

func isValidEmail(email string) bool {
	at := strings.Index(email, "@")
	dot := strings.LastIndex(email, ".")

	if at < 1 || dot < at+2 || dot+1 >= len(email) {
		return false
	}

	return true
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	post_title := r.FormValue("post-title")
	post_content := r.FormValue("post-content")

	if len(post_title) < 1 {
		http.Error(w, "post title must be at least 1 characters", http.StatusBadRequest)
		return
	}

	if len(post_content) < 1 {
		http.Error(w, "post content must be at least 1 characters", http.StatusBadRequest)
		return
	}

	database.InsertPost(post_title, post_content)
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
