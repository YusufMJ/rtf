package database

import "fmt"

func GetAllUsers() ([]string, error) {
	query := `SELECT nick FROM users`
	rows, err := DB.Query(query)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return nil, err
	}
	defer rows.Close()
	var users []string
	for rows.Next() {
		var user string
		err := rows.Scan(&user)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func GetUsersList(sender string) ([]ChatMessageDB, error) {
	query := `
WITH UniqueUsers AS (
    SELECT DISTINCT sender as username 
    FROM messages 
    WHERE receiver = ?
    UNION 
    SELECT DISTINCT receiver
    FROM messages 
    WHERE sender = ?
),
LastMessages AS (
    SELECT 
        u.username,
		m.id,
        m.sender,
        m.receiver,
        m.message,
        m.timestamp
    FROM UniqueUsers u
    LEFT JOIN messages m ON (
        m.id = (
            SELECT id
            FROM messages m2
            WHERE (m2.sender = u.username AND m2.receiver = ?)
               OR (m2.sender = ? AND m2.receiver = u.username)
            ORDER BY m2.id DESC
            LIMIT 1
        )
    )
)
SELECT 
	id,
    sender,
    receiver,
    message,
    timestamp
FROM LastMessages
ORDER BY timestamp DESC`
	rows, err := DB.Query(query, sender, sender, sender, sender)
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

func RemoveFromArray(arr []string, elem string) []string {
	for i, v := range arr {
		if v == elem {
			return append(arr[:i], arr[i+1:]...)
		}
	}
	return arr
}

func BuildChatList(all []string, online []ChatMessageDB, nickname string) ([]User, []User) {
	all = RemoveFromArray(all, nickname)
	nonChattedWith := []User{}
	chattedWith := []User{}
	for _, v := range online {
		if v.Sender == nickname {
			all = RemoveFromArray(all, v.Receiver)
			chattedWith = append(chattedWith, User{Username: v.Receiver, LastMessage: v.MessageContent})
		} else {
			all = RemoveFromArray(all, v.Sender)
			chattedWith = append(chattedWith, User{Username: v.Sender, LastMessage: v.MessageContent})
		}
	}
	for _, v := range all {
		nonChattedWith = append(nonChattedWith, User{Username: v})
	}
	return chattedWith, nonChattedWith
}

func SortUsersByAlpabeticalOrder(users []User) []User {
	for i := 0; i < len(users); i++ {
		for j := i + 1; j < len(users); j++ {
			if users[i].Username > users[j].Username {
				users[i], users[j] = users[j], users[i]
			}
		}
	}
	return users
}

func GetUserListsForUser(username string) ([]User, []User) {
	everyone, err := GetAllUsers()
	if err != nil {
		return nil, nil
	}
	chattedWith, err := GetUsersList(username)
	if err != nil {
		return nil, nil
	}
	chattedWithList, nonChattedWithList := BuildChatList(everyone, chattedWith, username)
	nonChattedWithList = SortUsersByAlpabeticalOrder(nonChattedWithList)
	return chattedWithList, nonChattedWithList
}
