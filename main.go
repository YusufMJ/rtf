package main

import (
	"fmt"
	"log"
	"net/http"

	"rtf/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// frontend
	http.HandleFunc("/", handlers.MainHandler)

	// backend auth
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	// backend rest
	http.HandleFunc("/getposts", handlers.SessionMiddleware(handlers.GetPostsHandler))
	http.HandleFunc("/createpost", handlers.SessionMiddleware(handlers.CreatePostHandler))
	http.HandleFunc("/getcategories", handlers.SessionMiddleware(handlers.GetCategories))
	http.HandleFunc("/addcomment", handlers.SessionMiddleware(handlers.AddComment))
	http.HandleFunc("/getcomments", handlers.SessionMiddleware(handlers.GetComments))

	// information for post
	http.HandleFunc("/getpostcategories", handlers.SessionMiddleware(handlers.GetPostCategoryHandler))
	http.HandleFunc("/getpostdetails", handlers.SessionMiddleware(handlers.GetPostDetailsHandler))

	// WS
	http.HandleFunc("/ws", handlers.WebSocketHandler)
	go handlers.HandleMessages()
	go handlers.HandleChatMessages()
	go handlers.HandleTypingInProgress()

	// chat
	http.HandleFunc("/sendMessage", handlers.SessionMiddleware(handlers.SendMessageHandler))
	http.HandleFunc("/loadOldMessages", handlers.SessionMiddleware(handlers.LoadOldMessagesHandler))
	http.HandleFunc("/typingInProgress", handlers.SessionMiddleware(handlers.TypingInProgressHandler))

	//chat helper
	http.HandleFunc("/doesUserExist", handlers.SessionMiddleware(handlers.DoesUserExistHandler))

	http.Handle("/Static/", http.StripPrefix("/Static/", http.FileServer(http.Dir("Static"))))
	fmt.Println("listening on: http://localhost:2004")
	err := http.ListenAndServe(":2004", nil)
	log.Fatal(err)
}
