package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"rtf/database"
	"rtf/validation"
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
	msg.MessageContent = strings.TrimSpace(msg.MessageContent)

	if database.UniqueNickname(msg.Receiver) {
		http.Error(w, "Receiver does not exist", http.StatusBadRequest)
		return
	}
	if msg.Sender == msg.Receiver {
		http.Error(w, "Cannot send message to yourself", http.StatusBadRequest)
		return
	}

	if !validation.IsValidMessage(msg.MessageContent) {
		http.Error(w, "only 1-20 characters, only letters, numbers and space are valid", http.StatusBadRequest)
		return
	}
	//if user is offline return error
	if !IsOnline(msg.Receiver) {
		http.Error(w, "User is offline", http.StatusBadRequest)
		return
	}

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
