package database

import (
	"database/sql"
	"log"
	_ "github.com/mattn/go-sqlite3"
)

type Post struct {
	ID          int    `json:"id"`
	PostTitle   string `json:"post_title"`
	PostContent string `json:"post_content"`
}

func GetPosts() ([]Post, error) {
	db, err := sql.Open("sqlite3", "marwa.db")
	if err != nil {
		log.Fatal(err)
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, post_title, post_content FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}
