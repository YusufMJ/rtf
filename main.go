package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"rtf/database"
	"rtf/handlers"

	"github.com/gofrs/uuid"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// frontend
	http.HandleFunc("/", mainHandler)

	// backend auth
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	// backend rest
	http.HandleFunc("/getposts", sessionMiddleware(handlers.GetPostsHandler))
	http.HandleFunc("/createpost", sessionMiddleware(handlers.CreatePostHandler))
	http.HandleFunc("/getcategories", sessionMiddleware(handlers.GetCategories))
	http.HandleFunc("/addcomment", sessionMiddleware(handlers.AddComment))
	http.HandleFunc("/getcomments", sessionMiddleware(handlers.GetComments))

	// information for post
	http.HandleFunc("/getpostcategories", sessionMiddleware(handlers.GetPostCategoryHandler))
	http.HandleFunc("/getpostdetails", sessionMiddleware(handlers.GetPostDetailsHandler))

	// WS
	http.HandleFunc("/ws", handlers.WebSocketHandler)
	go handlers.HandleMessages()
	go handlers.HandleChatMessages()

	// chat
	http.HandleFunc("/sendMessage", sessionMiddleware(handlers.SendMessageHandler))
	http.HandleFunc("/loadOldMessages", sessionMiddleware(handlers.LoadOldMessagesHandler))

	http.Handle("/Static/", http.StripPrefix("/Static/", http.FileServer(http.Dir("Static"))))
	fmt.Println("listening on: http://localhost:2004")
	err := http.ListenAndServe(":2004", nil)
	log.Fatal(err)
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	// locate the html file
	// parse the html
	// execute it

	cook, cookieFound := r.Cookie("session_id")
	// means we never used the website before so lets add the session_id as empty
	if cookieFound != nil {
		handlers.OverWriteCookieValue(w, r, uuid.Nil)
	} else if cook.Value == "" {
		// used website before and not logged in
	} else {
		// there is a session_id so we check if its valid or not

		// no true session exists
		activeSession, errForSes := database.SessionExists(cook.Value)
		if !activeSession || errForSes != nil {
			handlers.OverWriteCookieValue(w, r, uuid.Nil)
		}

		var err error
		_, err = database.GetAuthorFromSession(cook.Value)
		if err != nil {
			log.Println("Error in getting author", err)
			return
		}
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		// give internal server error
		log.Print(err)
		return
	}
	tmpl.Execute(w, nil)
}

func sessionMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("here")
		cook, cookieFound := r.Cookie("session_id")
		var author int

		// Check if session cookie exists

		fmt.Println(cook.Value)
		if cookieFound != nil || cook.Value == "" {
			fmt.Println("1", cookieFound != nil, cook.Value)
			ErrorPage(w, r, http.StatusUnauthorized)
			handlers.OverWriteCookieValue(w, r, uuid.Nil)
			return
		}

		// Check if session is valid
		activeSession, err := database.SessionExists(cook.Value)
		if !activeSession || err != nil {
			fmt.Println("2")
			handlers.OverWriteCookieValue(w, r, uuid.Nil)
			ErrorPage(w, r, http.StatusUnauthorized)
			return
		}

		// Get author from session if session exists
		author, err = database.GetAuthorFromSession(cook.Value)
		if err != nil {
			fmt.Println("3")
			handlers.OverWriteCookieValue(w, r, uuid.Nil)
			log.Println("Error getting author", err)
			ErrorPage(w, r, http.StatusInternalServerError)
			return
		}

		// Set the author value in the request context for later use in handlers
		r = r.WithContext(context.WithValue(r.Context(), "author", author))

		fmt.Println("out")

		// Proceed to the handler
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
