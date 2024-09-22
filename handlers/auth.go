package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rtf/database"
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
	// confirmpassword := r.FormValue("confirm-password")

	if len(nickname) < 1 {
		http.Error(w, "nickname must be at least 1 characters", http.StatusBadRequest)
		return
	}

	if len(firstname) < 3 {
		http.Error(w, "first name must be at least 3 character", http.StatusBadRequest)
		return
	}

	database.InsertUser(nickname, firstname, password)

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
