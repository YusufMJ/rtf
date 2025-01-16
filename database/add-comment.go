package database

import (
	"fmt"
	"time"
)

func InsertComment(post_id, post_comment, user_id string) (int, string, error) {
	insertPostSQL := `INSERT INTO comments(post_comment, user_id, post_id, created_at) VALUES (?, ?, ?, ?)`
	statement, err := DB.Prepare(insertPostSQL)
	if err != nil {
		fmt.Println("Error preparing statement:", err.Error())
		return 0, "", err
	}
	defer statement.Close()

	currentTime := time.Now().Format("2006-01-02 15:04:05")

	result, err := statement.Exec(post_comment, user_id, post_id, currentTime)
	if err != nil {
		fmt.Println("Error executing statement:", err.Error())
		return 0, "", err
	}

	commentID, err := result.LastInsertId()
	if err != nil {
		fmt.Println("Error getting last insert ID:", err.Error())
		return 0, "", err
	}

	return int(commentID), currentTime, nil
}
