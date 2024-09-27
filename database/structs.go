package database

import (
	_ "github.com/mattn/go-sqlite3"
)

type Post struct {
	ID          int    `json:"id"`
	PostTitle   string `json:"post_title"`
	PostContent string `json:"post_content"`
}
