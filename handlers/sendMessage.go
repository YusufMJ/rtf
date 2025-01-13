package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"rtf/database"
)

func SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	cook, _ := r.Cookie("session_id")
	username, err := database.GetUsernameFromSession(cook.Value)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	var msg database.ChatMessageDB
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		fmt.Printf("err: %v\n", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	msg.Sender = username
	msg.Message = true

	timestamp, err := database.InsertMessage(msg.Sender, msg.Receiver, msg.MessageContent)
	if err != nil {
		log.Println("Error saving message to database:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	msg.Timestamp = timestamp

	chatBroadcast <- msg

	fmt.Printf("Received message from %s to %s: %s\n", msg.Sender, msg.Receiver, msg.MessageContent)
	w.WriteHeader(http.StatusOK)
}
