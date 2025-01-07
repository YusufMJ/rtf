package database

import "fmt"

func GetMessagesAfterId(sender, receiver, lastMessageId string, limit int) ([]ChatMessageDB, error) {
	query := `
		SELECT id, sender, receiver, message, timestamp 
		FROM messages 
		WHERE ((sender = ? AND receiver = ?) OR (sender = ? AND receiver = ?))
		AND (? = '' OR id < ?)
		ORDER BY timestamp DESC 
		LIMIT ?`
	rows, err := DB.Query(query, sender, receiver, receiver, sender, lastMessageId, lastMessageId, limit)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return nil, err
	}
	defer rows.Close()
	var messages []ChatMessageDB
	for rows.Next() {
		var msg ChatMessageDB
		err := rows.Scan(&msg.ID, &msg.Sender, &msg.Receiver, &msg.MessageContent, &msg.Timestamp)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, nil
}
