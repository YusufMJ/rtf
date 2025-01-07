package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"rtf/handlers"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// frontend
	http.HandleFunc("/", mainHandler)

	// backend
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/getposts", handlers.GetPostsHandler)
	http.HandleFunc("/createpost", handlers.CreatePostHandler)
	http.HandleFunc("/getcategories", handlers.GetCategories)
	http.HandleFunc("/addcomment", handlers.AddComment)
	http.HandleFunc("/getcomments", handlers.GetComments)

	// information for post
	http.HandleFunc("/getpostcategories", handlers.GetPostCategoryHandler)
	http.HandleFunc("/getpostdetails", handlers.GetPostDetailsHandler)

	// chat
	http.HandleFunc("/sendMessage", handlers.SendMessageHandler)
	http.HandleFunc("/loadOldMessages", handlers.LoadOldMessagesHandler)

	http.Handle("/Static/", http.StripPrefix("/Static/", http.FileServer(http.Dir("Static"))))
	fmt.Println("listening on: http://localhost:2004")
	err := http.ListenAndServe(":2004", nil)
	log.Fatal(err)
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	// locate the html file
	// parse the html
	// execute it
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		// give internal server error
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}
