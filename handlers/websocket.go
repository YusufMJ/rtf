package handlers

import (
	"fmt"
	"log"
	"net/http"

	"rtf/database"

	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
)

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

func HandleTypingInProgress() {
	for {
		msg := <-typingBroadcast
		for client, username := range clients {
			if username == msg.Receiver {
				muWrite.Lock()
				err := client.WriteJSON(msg)
				muWrite.Unlock()
				if err != nil {
					fmt.Println("Error broadcasting typing message to recipient:", err)
					client.Close()
					delete(clients, client)
				}
			}
		}
	}
}
