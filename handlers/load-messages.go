package handlers

import (
	"encoding/json"
	"net/http"

	"rtf/database"
)

func LoadOldMessagesHandler(w http.ResponseWriter, r *http.Request) {
	receiver := r.URL.Query().Get("receiver")
	lastMessageId := r.URL.Query().Get("lastMessageId")
	cook, _ := r.Cookie("session_id")
	username, err := database.GetUsernameFromSession(cook.Value)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	sender := username                                                                   // Get the last message ID from the request
	limit := 10                                                                          // Number of messages to load
	messages, err := database.GetMessagesAfterId(sender, receiver, lastMessageId, limit) // Fetch messages after the last message ID
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(messages); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}
