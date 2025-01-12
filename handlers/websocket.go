package handlers

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"rtf/database"

	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
)

var (
	clients   = make(map[*websocket.Conn]string) // Track connected clients with their usernames
	broadcast = make(chan Message)               // Channel for broadcasting messages
	mu        sync.Mutex                         // Mutex to protect access to clients
)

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
		OverWriteCookieValue(w, r, uuid.Nil)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if cook.Value == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	activeSession, errForSes := database.SessionExists(cook.Value)
	if !activeSession || errForSes != nil {
		OverWriteCookieValue(w, r, uuid.Nil)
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

var (
	muWrite       sync.Mutex                          // Mutex for writing to WebSocket connections
	chatBroadcast = make(chan database.ChatMessageDB) // Channel for broadcasting chat messages
)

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
