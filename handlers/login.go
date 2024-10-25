package handlers

import (
	"net/http"

	"rtf/database"
	"rtf/response"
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
