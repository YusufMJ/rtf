package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"rtf/database"
	"rtf/response"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	nickname := r.FormValue("nick-name")
	password := r.FormValue("password")
	var errorMsg strings.Builder

	IsRegistered := true

	_, sid, err := database.Login(nickname, password, r)
	if err != nil && (err.Error() == "invalid credentials" || err.Error() == "sql: no rows in result set") {
		// bad request
		w.WriteHeader(http.StatusBadRequest)
		errorMsg.WriteString(http.StatusText(http.StatusBadRequest) + "\n")
		IsRegistered = false

	} else if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		errorMsg.WriteString(http.StatusText(http.StatusInternalServerError) + "\n")
		IsRegistered = false
		fmt.Println("we are there6", errorMsg.String())

	}

	if errorMsg.Len() > 0 {
		responseMessage := response.Login{
			Success:      true,
			IsLoggedIn:   IsRegistered,
			ErrorMessage: errorMsg.String(),
		}
		response.SendJSONToClient(w, responseMessage, http.StatusOK)
		return
	}

	OverWriteCookieValue(w, r, sid)

	responseMessage := response.Login{
		Success:      true,
		IsLoggedIn:   IsRegistered,
		ErrorMessage: errorMsg.String(),
	}

	response.SendJSONToClient(w, responseMessage, http.StatusOK)
}
