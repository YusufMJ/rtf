package database

import (
	"fmt"
)

func InsertPost(post_title, post_content, created_at string) int {
	insertPostSQL := `INSERT INTO posts(post_title, post_content, created_at) VALUES (?, ?, ?)`
	statement, err := DB.Prepare(insertPostSQL)
	if err != nil {
		fmt.Println("Error preparing statement:", err.Error())
		return 0
	}
	defer statement.Close()

	// Execute the statement and get the result
	result, err := statement.Exec(post_title, post_content, created_at)
	if err != nil {
		fmt.Println("Error executing statement:", err.Error())
		return 0
	}

	// Retrieve the ID of the newly inserted post
	postID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("Error getting last insert ID:", err.Error())
		return 0
	}

	return int(postID)
}
