package database

import (
	"database/sql"
	"fmt"
	"os"
)

func UniqueNickname(name string) bool {
	rows, err := DB.Query("SELECT id FROM users WHERE nick = ?", name)
	if err != nil {
		fmt.Println(err.Error())
	}
	defer rows.Close()

	return !rows.Next()
}

func UniqueEmail(email string) bool {
	rows, err := DB.Query("SELECT id FROM users WHERE email = ?", email)
	if err != nil {
		fmt.Println(err.Error())
	}
	defer rows.Close()

	return !rows.Next()
}

func loadSchema(filename string) error {
	schema, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	_, err = DB.Exec(string(schema))
	return err
}

func GetUsernameFromSession(sessionID string) (string, error) {
	var username string
	// Prepare the SQL statement to select the username based on the session ID
	query := "SELECT nick FROM users WHERE session_id = ?"
	err := DB.QueryRow(query, sessionID).Scan(&username)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no user found for session ID: %s", sessionID)
		}
		return "", fmt.Errorf("error querying username: %v", err)
	}
	return username, nil
}
