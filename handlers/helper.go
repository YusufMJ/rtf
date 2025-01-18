package handlers

import (
	"net/http"
	"rtf/database"
	"rtf/response"

	"github.com/gofrs/uuid"
)

func OverWriteCookieValue(w http.ResponseWriter, r *http.Request, sid uuid.UUID) {
	var val string
	if sid != uuid.Nil {
		val = sid.String()
	}
	cookie := http.Cookie{
		Name:     "session_id",
		Value:    val,
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &cookie)
}

func DoesUserExistHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("user")
	err := ""
	Succeed := true
	status := http.StatusOK

	cook, _ := r.Cookie("session_id")
	us, err2 := database.GetUsernameFromSession(cook.Value)
	if err2 != nil {
		err += "issue with server"
	}
	if us == username {
		err += "Cannot send message to yourself"
		status = http.StatusBadRequest
		Succeed = false
	}
	if database.UniqueNickname(username) {
		err += "User does not exist"
		status = http.StatusBadRequest
		Succeed = false
	}

	responseMessage := response.CreatePost{
		Success:      Succeed,
		ErrorMessage: err,
	}
	response.SendJSONToClient(w, responseMessage, status)
}

func IsOnline(username string) bool {
	for _, user := range clients {
		if user == username {
			return true
		}
	}
	return false
}
