package handlers

import (
	"html/template"
	"log"
	"net/http"
	"rtf/database"
	"strings"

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

	//if not a valid frontend path error 404 page not found, the valid frontend pathes are /, /signin, /signup, /logout, /chat/*, /create, /post/*
	// Valid frontend paths
	validPaths := []string{"/", "/signin", "/signup", "/logout", "/create"}

	// Check if the current URL path matches any of the valid paths
	isValidPath := false
	for _, path := range validPaths {
		if strings.EqualFold(r.URL.Path, path) || strings.HasPrefix(r.URL.Path, "/chat/") || strings.HasPrefix(r.URL.Path, "/post/") {
			isValidPath = true
			break
		}
	}

	// If the URL path is invalid, return a 404
	if !isValidPath {
		w.WriteHeader(http.StatusNotFound)
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		log.Print(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
