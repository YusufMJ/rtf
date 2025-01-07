package handlers

import (
	"net/http"

	"rtf/database"
	"rtf/response"

	"github.com/gofrs/uuid"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	nickname := r.FormValue("nick-name")
	password := r.FormValue("password")
	IsRegistered := database.IsRegistered(nickname, password)

	responseMessage := response.Login{
		Success:      true,
		IsLoggedIn:   IsRegistered,
		ErrorMessage: "",
	}

	response.SendJSONToClient(w, responseMessage, http.StatusOK)
}

func getUUID(r *http.Request) uuid.UUID {
	cook, valid := r.Cookie("session_id")
	// Check if the user already has an active session
	if valid != nil || cook.Value != "" {
		return uuid.Nil
	}

	// newSessionID := uuid.gen()

	return uuid.Nil

}
