package handlers

import (
	"rtf/database"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	clients         = make(map[*websocket.Conn]string)
	broadcast       = make(chan Message)
	mu              sync.Mutex
	muWrite         sync.Mutex
	chatBroadcast   = make(chan database.ChatMessageDB)
	typingBroadcast = make(chan TypingMessage)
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

type ChatMessage struct {
	Message        bool      `json:"message"`
	MessageContent string    `json:"messageContent"`
	Type           string    `json:"type"`
	Receiver       string    `json:"receiver"`
	Sender         string    `json:"sender"`
	Timestamp      time.Time `json:"timestamp"`
}

type TypingMessage struct {
	Message  bool   `json:"message"`
	Type     string `json:"type"`
	IsTyping bool   `json:"is-typing"`
	Sender   string `json:"sender"`
	Receiver string `json:"receiver"`
}
