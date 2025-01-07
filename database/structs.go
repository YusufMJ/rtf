package database

import (
	_ "github.com/mattn/go-sqlite3"
)

type Post struct {
	ID          int    `json:"id"`
	PostTitle   string `json:"post_title"`
	PostContent string `json:"post_content"`
	CreatedAt   string `json:"created_at"`
}

type Category struct {
	ID           int    `json:"id"`
	PostCategory string `json:"post_category"`
}

type Comment struct {
	ID          int    `json:"id"`
	PostComment   string `json:"post_comment"`
	UserName string `json:"user_name"`
}
