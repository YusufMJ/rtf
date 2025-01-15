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
	clients   = make(map[*websocket.Conn]string)
	broadcast = make(chan Message)
	mu        sync.Mutex
)

type Message struct {
	Message     bool             `json:"message"`
	Type        string           `json:"type"`
	PostID      string           `json:"postid,omitempty"`
	Comment     database.Comment `json:"comment,omitempty"`
	Post        database.Post    `json:"post,omitempty"`
	OnlineUsers []string         `json:"onlineusers,omitempty"`
	CWUserList  []database.User  `json:"cw-user-list,omitempty"`
	NCWUserList []database.User  `json:"ncw-user-list,omitempty"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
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

	for client, user := range clients {
		if user == username {
			client.Close()
			delete(clients, client)
			fmt.Println("Closed old connection for user:", username)
			break
		}
	}

	clients[conn] = username

	msg := Message{
		Message: true,
		Type:    "connected",
	}

	err = conn.WriteJSON(msg)
	if err != nil {
		fmt.Println("Error sending connection message:", err)
		return
	}
	fmt.Println(username, "has connected")

	broadcastOnlineUsers()

	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			fmt.Println("Error reading json:", err)
			delete(clients, conn)
			broadcastOnlineUsers()
			break
		}

		fmt.Println("Received message:", msg)
	}
}

func HandleMessages() {
	for {
		msg := <-broadcast
		mu.Lock()
		for client := range clients {
			muWrite.Lock()
			err := client.WriteJSON(msg)
			muWrite.Unlock()
			if err != nil {
				fmt.Println("Error broadcasting message:", err)
				client.Close()
				delete(clients, client)
			}
		}
		mu.Unlock()
	}
}

func broadcastOnlineUsers() {

	for client, username := range clients {

		CWUserList, NCWUserList := database.GetUserListsForUser(username)

		onlineUsers := make([]string, 0, len(clients))
		for _, clientUsername := range clients {
			for i := 0; i < len(CWUserList); i++ {
				if CWUserList[i].Username == clientUsername {
					CWUserList[i].Online = true
				}
			}
			for i := 0; i < len(NCWUserList); i++ {
				if NCWUserList[i].Username == clientUsername {
					NCWUserList[i].Online = true
				}
			}

			onlineUsers = append(onlineUsers, clientUsername)
		}

		msg := Message{
			Message:     true,
			Type:        "onlineusers",
			OnlineUsers: onlineUsers,
			CWUserList:  CWUserList,
			NCWUserList: NCWUserList,
		}

		muWrite.Lock()
		err := client.WriteJSON(msg)
		muWrite.Unlock()

		if err != nil {
			fmt.Println("Error broadcasting message:", err)
			client.Close()
			delete(clients, client)
		}
	}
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
	muWrite       sync.Mutex
	chatBroadcast = make(chan database.ChatMessageDB)
)

func HandleChatMessages() {
	for {
		msg := <-chatBroadcast
		for client, username := range clients {
			if username == msg.Sender {
				muWrite.Lock()
				err := client.WriteJSON(msg)
				muWrite.Unlock()
				broadcastOnlineUsers()
				if err != nil {
					fmt.Println("Error broadcasting chat message to sender:", err)
					client.Close()
					delete(clients, client)
				}
			}
		}

		for client, username := range clients {
			if username == msg.Receiver {
				muWrite.Lock()
				err := client.WriteJSON(msg)
				muWrite.Unlock()
				if err != nil {
					fmt.Println("Error broadcasting chat message to recipient:", err)
					client.Close()
					delete(clients, client)
				}
			}
		}
	}
}

func IsOnline(username string) bool {
	for _, user := range clients {
		if user == username {
			return true
		}
	}
	return false
}
