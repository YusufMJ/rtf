package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"rtf/database"
)

func SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	sender := "1"
	var msg database.ChatMessageDB
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		fmt.Printf("err: %v\n", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	msg.Sender = sender
	msg.Message = true
	// Save the message to the database
	timestamp, err := database.InsertMessage(msg.Sender, msg.Receiver, msg.MessageContent)
	if err != nil {
		log.Println("Error saving message to database:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	msg.Timestamp = timestamp
	// Broadcast the chat message to the chatBroadcast channel
	// chatBroadcast <- msg

	fmt.Printf("Received message from %s to %s: %s\n", msg.Sender, msg.Receiver, msg.MessageContent)
	// Respond with a success status
	w.WriteHeader(http.StatusOK)
}
