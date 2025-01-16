package handlers

import (
	"net/http"
	"strings"

	"rtf/database"
	"rtf/response"
	"rtf/validation"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	nickname := strings.ToLower(strings.TrimSpace(r.FormValue("nick-name")))
	firstname := strings.ToLower(strings.TrimSpace(r.FormValue("first-name")))
	password := r.FormValue("password")
	confirmpassword := r.FormValue("confirm-password")
	lastname := strings.ToLower(strings.TrimSpace(r.FormValue("last-name")))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	age := r.FormValue("age")
	gender := r.FormValue("gender")

	var errorMsg strings.Builder

	if !validation.IsValidNickname(nickname) {
		errorMsg.WriteString("Nickname must be 1-20 characters, only letters, numbers and underscore are allowed\n")
	}

	if !validation.IsValidName(firstname) || !validation.IsValidName(lastname) {
		errorMsg.WriteString("First and last name must 3-50 characters, only letters are allowed\n")
	}

	if !validation.IsValidEmail(email) {
		errorMsg.WriteString("Invalid email format\n")
	}

	if !validation.IsValidAge(age) {
		errorMsg.WriteString("Age must be in the range of 12-120\n")
	}

	if !validation.IsValidGender(gender) {
		errorMsg.WriteString("Gender must be 'male' or 'female'\n")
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
		responseMessage := response.Register{
			Success:      false,
			Nicks:        nil,
			ErrorMessage: errorMsg.String(),
		}
		response.SendJSONToClient(w, responseMessage, http.StatusBadRequest)
		return
	}

	database.InsertUser(nickname, firstname, lastname, email, age, gender, password)

	dataa := database.GetAllNicks()

	responseMessage := response.Register{
		Success:      true,
		Nicks:        dataa,
		ErrorMessage: "",
	}

	response.SendJSONToClient(w, responseMessage, http.StatusOK)
}
