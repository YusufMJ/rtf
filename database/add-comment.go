package database

import (
	"fmt"
)

func InsertComment(post_id, post_comment, user_id string) (int, error) {
	insertPostSQL := `INSERT INTO comments(post_comment, user_id, post_id) VALUES (?, ?, ?)`
	statement, err := DB.Prepare(insertPostSQL)
	if err != nil {
		fmt.Println("Error preparing statement:", err.Error())
		return 0, err
	}
	defer statement.Close()

	// Execute the statement and get the result
	result, err := statement.Exec(post_comment, user_id, post_id)
	if err != nil {
		fmt.Println("Error executing statement:", err.Error())
		return 0, err
	}

	// Retrieve the ID of the newly inserted post
	commentID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("Error getting last insert ID:", err.Error())
		return 0, err
	}

	return int(commentID), nil
}
