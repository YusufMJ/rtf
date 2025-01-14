package handlers

import (
	"html/template"
	"log"
	"net/http"
	"rtf/database"

	"github.com/gofrs/uuid"
)

func MainHandler(w http.ResponseWriter, r *http.Request) {
	cook, cookieFound := r.Cookie("session_id")
	if cookieFound != nil {
		OverWriteCookieValue(w, r, uuid.Nil)
	} else {
		// no true session exists
		activeSession, errForSes := database.SessionExists(cook.Value)
		if !activeSession || errForSes != nil {
			OverWriteCookieValue(w, r, uuid.Nil)
		}
		var err error
		_, err = database.GetAuthorFromSession(cook.Value)
		if err != nil {
			log.Println("Error in getting author", err)
		}
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		log.Print(err)
		return
	}
	tmpl.Execute(w, nil)
}
