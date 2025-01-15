package database

import (
	"fmt"
	"time"
)

func InsertMessage(sender, receiver, message string) (time.Time, error) {
	fmt.Printf("sender: %v\n", sender)
	fmt.Printf("receiver: %v\n", receiver)
	statement, err := DB.Prepare("INSERT INTO messages (sender, receiver, message) VALUES (?, ?, ?) RETURNING timestamp")
	if err != nil {
		return time.Time{}, err
	}
	defer statement.Close()
	var timestamp time.Time
	err = statement.QueryRow(sender, receiver, message).Scan(&timestamp)
	if err != nil {
		return time.Time{}, err
	}
	return timestamp, nil
}
