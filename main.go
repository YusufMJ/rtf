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
	http.HandleFunc("/getposts", handlers.GetPostsHandler)
	http.HandleFunc("/createpost", handlers.CreatePostHandler)
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.Handle("/Static/", http.StripPrefix("/Static/", http.FileServer(http.Dir("Static"))))
	fmt.Print("listening on: http://localhost:2004")
	err := http.ListenAndServe(":2004", nil)
	log.Fatal(err)
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	//locate the html file
	//parse the html
	//execute it

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	tmpl, err := template.ParseFiles("index-post.html")
	if err != nil {
		//give internal server error
		log.Fatal(err)

	}
	tmpl.Execute(w, nil)
}
