package database

import (
	"fmt"
)

func InsertPost(user_id int, post_title, post_content, created_at string) (int, error) {
	insertPostSQL := `INSERT INTO posts(post_title, post_content, created_at, user_id) VALUES (?, ?, ?, ?)`
	statement, err := DB.Prepare(insertPostSQL)
	if err != nil {
		fmt.Println("Error preparing statement:", err.Error())
		return 0, err
	}
	defer statement.Close()

	// Execute the statement and get the result
	result, err := statement.Exec(post_title, post_content, created_at, user_id)
	if err != nil {
		fmt.Println("Error executing statement:", err.Error())
		return 0, err
	}

	// Retrieve the ID of the newly inserted post
	postID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("Error getting last insert ID:", err.Error())
		return 0, err
	}

	return int(postID), nil
}
