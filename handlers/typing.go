package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rtf/database"
)

func TypingInProgressHandler(w http.ResponseWriter, r *http.Request) {
	cook, _ := r.Cookie("session_id")
	username, err := database.GetUsernameFromSession(cook.Value)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	var msg TypingMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		fmt.Printf("err: %v\n", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	msg.Sender = username
	msg.Message = true
	msg.Type = "typing"

	if database.UniqueNickname(msg.Receiver) {
		http.Error(w, "Receiver does not exist", http.StatusBadRequest)
		return
	}
	if msg.Sender == msg.Receiver {
		http.Error(w, "Cannot send message to yourself", http.StatusBadRequest)
		return
	}

	//if user is offline return error
	if !IsOnline(msg.Receiver) {
		http.Error(w, "User is offline", http.StatusBadRequest)
		return
	}

	fmt.Println("Typing message received from", msg.Sender, "to", msg.Receiver)

	typingBroadcast <- msg

	w.WriteHeader(http.StatusOK)
}
