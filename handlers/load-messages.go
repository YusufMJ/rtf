package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"rtf/database"
)

func LoadOldMessagesHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("hi")
	receiver := r.URL.Query().Get("receiver")
	lastMessageId := r.URL.Query().Get("lastMessageId")
	sender := "1"                                                                        // Get the last message ID from the request
	limit := 10                                                                          // Number of messages to load
	messages, err := database.GetMessagesAfterId(sender, receiver, lastMessageId, limit) // Fetch messages after the last message ID
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	// Send the messages back to the client
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(messages); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}
