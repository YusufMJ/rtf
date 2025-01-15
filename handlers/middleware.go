package handlers

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"rtf/database"

	"github.com/gofrs/uuid"
)

func SessionMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		cook, cookieFound := r.Cookie("session_id")
		var author int

		// Check if session cookie exists
		if cookieFound != nil || cook.Value == "" {
			ErrorPage(w, r, http.StatusUnauthorized)
			OverWriteCookieValue(w, r, uuid.Nil)
			return
		}

		// Check if session is valid
		activeSession, err := database.SessionExists(cook.Value)
		if !activeSession || err != nil {
			OverWriteCookieValue(w, r, uuid.Nil)
			ErrorPage(w, r, http.StatusUnauthorized)
			return
		}

		// Get author from session if session exists
		author, err = database.GetAuthorFromSession(cook.Value)
		if err != nil {
			OverWriteCookieValue(w, r, uuid.Nil)
			log.Println("Error getting author", err)
			ErrorPage(w, r, http.StatusInternalServerError)
			return
		}

		// Set the author value in the request context for later use in handlers
		r = r.WithContext(context.WithValue(r.Context(), "author", author))

		next(w, r)
	}
}

func ErrorPage(w http.ResponseWriter, r *http.Request, statusCode int) {
	w.WriteHeader(statusCode)
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		// give internal server error
		log.Print(err)
		return
	}
	tmpl.Execute(w, nil)
}
