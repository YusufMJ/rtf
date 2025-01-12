package handlers

import (
	"net/http"
	"rtf/database"
	"rtf/response"

	"github.com/gofrs/uuid"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cook, cookieFound := r.Cookie("session_id")
	if cookieFound == nil && cook.Value != "" {
		username, err := database.GetUsernameFromSession(cook.Value)
		if err == nil {
			for client, user := range clients {
				if user == username {
					client.Close()
					delete(clients, client)
					break
				}
			}
		}
	}
	OverWriteCookieValue(w, r, uuid.Nil)
	responseMessage := response.Login{
		Success:      true,
		IsLoggedIn:   false,
		ErrorMessage: "",
	}
	response.SendJSONToClient(w, responseMessage, http.StatusOK)

}
