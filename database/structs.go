package database

import (
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Post struct {
	ID          int    `json:"id"`
	PostTitle   string `json:"post_title"`
	PostContent string `json:"post_content"`
	CreatedAt   string `json:"created_at"`
	Username    string `json:"username"`
}

type Category struct {
	ID           int    `json:"id"`
	PostCategory string `json:"post_category"`
}

type Comment struct {
	ID          int    `json:"id"`
	PostComment string `json:"post_comment"`
	UserName    string `json:"user_name"`
	CreatedAt   string `json:"created_at"`
}

type ChatMessageDB struct {
	ID             int       `json:"id"`
	Message        bool      `json:"message"`
	MessageContent string    `json:"messageContent"`
	Type           string    `json:"type"`
	Receiver       string    `json:"receiver"`
	Sender         string    `json:"sender"`
	Timestamp      time.Time `json:"timestamp"`
}

type User struct {
	Username    string `json:"username"`
	LastMessage string `json:"lastMessage,omitempty"`
	Online      bool   `json:"online"`
}
