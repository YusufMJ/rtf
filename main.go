package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"

	"rtf/database"
	"rtf/handlers"

	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// frontend
	http.HandleFunc("/", mainHandler)

	// backend auth
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	//backend rest
	http.HandleFunc("/getposts", sessionMiddleware(handlers.GetPostsHandler))
	http.HandleFunc("/createpost", sessionMiddleware(handlers.CreatePostHandler))
	http.HandleFunc("/getcategories", sessionMiddleware(handlers.GetCategories))
	http.HandleFunc("/addcomment", sessionMiddleware(handlers.AddComment))
	http.HandleFunc("/getcomments", sessionMiddleware(handlers.GetComments))

	// information for post
	http.HandleFunc("/getpostcategories", sessionMiddleware(handlers.GetPostCategoryHandler))
	http.HandleFunc("/getpostdetails", sessionMiddleware(handlers.GetPostDetailsHandler))

	//WS
	http.HandleFunc("/ws", sessionMiddleware(WebSocketHandler))
	go HandleMessages()
	go HandleChatMessages() // Start handling chat messages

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
	//means we never used the website before so lets add the session_id as empty
	if cookieFound != nil {
		handlers.OverWriteCookieValue(w, r, uuid.Nil)
	} else if cook.Value == "" {
		//used website before and not logged in
	} else {
		//there is a session_id so we check if its valid or not

		//no true session exists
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

var clients = make(map[*websocket.Conn]string) // Track connected clients with their usernames
var broadcast = make(chan Message)             // Channel for broadcasting messages
var mu sync.Mutex                              // Mutex to protect access to clients
type Message struct {
	Message     bool     `json:"message"`
	Type        string   `json:"type"`
	OnlineUsers []string `json:"onlineusers,omitempty"` // List of online users
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins
	},
}

func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("WebSocket connection request received")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error while upgrading connection:", err)
		return
	}
	defer conn.Close()
	cook, cookieFound := r.Cookie("session_id")
	if cookieFound != nil {
		handlers.OverWriteCookieValue(w, r, uuid.Nil)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if cook.Value == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	activeSession, errForSes := database.SessionExists(cook.Value)
	if !activeSession || errForSes != nil {
		handlers.OverWriteCookieValue(w, r, uuid.Nil)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	username, err := database.GetUsernameFromSession(cook.Value)
	if err != nil {
		log.Println("Error in getting author", err)
		return
	}
	// Check if the username is already connected
	for client, user := range clients {
		if user == username {
			// Close the old connection
			client.Close()
			delete(clients, client) // Remove the old client from the map
			fmt.Println("Closed old connection for user:", username)
			break
		}
	}
	// Register new client with username
	clients[conn] = username // Store username directly
	// Send a message to the client indicating successful connection
	msg := Message{
		Message: true,
		Type:    "connected",
	}
	err = conn.WriteJSON(msg)
	if err != nil {
		fmt.Println("Error sending connection message:", err)
		return
	}
	fmt.Println(username, " has connected")
	// Broadcast the updated list of online users
	broadcastOnlineUsers()
	// Example of how you might handle messages from this client
	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			fmt.Println("Error reading json:", err)
			delete(clients, conn)  // Remove client on disconnect
			broadcastOnlineUsers() // Broadcast updated list on disconnect
			break
		}
		// Handle the message from client if needed
		fmt.Println("Received message:", msg)
	}
}

func HandleMessages() {
	for {
		// Wait for the next broadcast message
		msg := <-broadcast
		mu.Lock() // Lock the mutex before accessing the clients map
		for client := range clients {
			muWrite.Lock() // Lock for writing to the WebSocket
			err := client.WriteJSON(msg)
			muWrite.Unlock() // Unlock after writing
			if err != nil {
				fmt.Println("Error broadcasting message:", err)
				client.Close()
				delete(clients, client) // Remove the client from the map on error
			}
		}
		mu.Unlock() // Unlock the mutex after done
	}
}

// Function to broadcast the list of online users
func broadcastOnlineUsers() {
	onlineUsers := make([]string, 0, len(clients))
	for _, username := range clients {
		onlineUsers = append(onlineUsers, username)
	}
	msg := Message{
		Message:     true,
		Type:        "onlineusers",
		OnlineUsers: onlineUsers,
	}
	broadcast <- msg
}

type ChatMessage struct {
	Message        bool      `json:"message"`
	MessageContent string    `json:"messageContent"`
	Type           string    `json:"type"`
	Receiver       string    `json:"receiver"`
	Sender         string    `json:"sender"`
	Timestamp      time.Time `json:"timestamp"` // Add Timestamp field
}

var muWrite sync.Mutex                     // Mutex for writing to WebSocket connections
var chatBroadcast = make(chan ChatMessage) // Channel for broadcasting chat messages
func HandleChatMessages() {
	for {
		// Wait for the next chat message
		msg := <-chatBroadcast
		// Send the message to the sender
		for client, username := range clients {
			if username == msg.Sender {
				muWrite.Lock() // Lock for writing to the WebSocket
				err := client.WriteJSON(msg)
				muWrite.Unlock() // Unlock after writing
				if err != nil {
					fmt.Println("Error broadcasting chat message to sender:", err)
					client.Close()
					delete(clients, client) // Remove the client from the map on error
				}
			}
		}
		// Send the message to the recipient
		for client, username := range clients {
			if username == msg.Receiver {
				muWrite.Lock() // Lock for writing to the WebSocket
				err := client.WriteJSON(msg)
				muWrite.Unlock() // Unlock after writing
				if err != nil {
					fmt.Println("Error broadcasting chat message to recipient:", err)
					client.Close()
					delete(clients, client) // Remove the client from the map on error
				}
			}
		}
	}
}
