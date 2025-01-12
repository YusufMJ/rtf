package handlers

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var clients = make(map[*websocket.Conn]string)
var broadcast = make(chan Message)
var mu sync.Mutex

type Message struct {
	Message     bool     `json:"message"`
	Type        string   `json:"type"`
	OnlineUsers []string `json:"onlineusers,omitempty"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}
