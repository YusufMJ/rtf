package database

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gofrs/uuid"
)

func IsRegistered(nameOrEmail, password string) bool {
	rows, err := DB.Query("SELECT id, nick, password FROM users WHERE (nick = ? OR email = ?) AND password = ?", nameOrEmail, nameOrEmail, password)
	if err != nil {
		fmt.Println(err.Error())
	}
	defer rows.Close()

	return rows.Next()
}

// useless function we will remove once we are done with login
func GetAllNicks() []string {
	rows, err := DB.Query("SELECT id, nick FROM users")
	if err != nil {
		fmt.Println(err.Error())
	}
	defer rows.Close()

	var nicks []string
	for rows.Next() {
		var id int
		var nick string
		rows.Scan(&id, &nick)
		nicks = append(nicks, nick)
	}
	return nicks
}

func Login(nameOrEmail, inputPassword string, r *http.Request) (int, uuid.UUID, error) {
	statement, err := DB.Prepare("SELECT id, email, nick, password, session_id FROM users WHERE (nick = ? OR email = ?) AND password = ?")
	if err != nil {
		return 0, uuid.Nil, err
	}
	defer statement.Close()
	var id int
	var email string
	var username string
	var password string
	var sessionID sql.NullString
	row := statement.QueryRow(nameOrEmail, nameOrEmail, inputPassword)
	err = row.Scan(&id, &email, &username, &password, &sessionID)
	if err != nil {
		return 0, uuid.Nil, err
	}

	cook, valid := r.Cookie("session_id")

	if valid != nil || cook.Value != "" {
		return 0, uuid.Nil, fmt.Errorf("user already has an active session")
	}

	newSessionID := generateSessionID()

	_, err = DB.Exec("UPDATE users SET session_id = ? WHERE id = ?", newSessionID, id)
	if err != nil {
		return 0, uuid.Nil, err
	}
	return id, newSessionID, nil
}

func generateSessionID() uuid.UUID {
	u2, err := uuid.NewV4()
	if err != nil {
		log.Printf("failed to generate UUID: %v", err)
		return uuid.Nil
	}
	log.Printf("generated Version 4 UUID %v", u2)
	return u2
}

func SessionExists(session string) (bool, error) {
	statement, err := DB.Prepare("SELECT id FROM users WHERE session_id = ?")
	if err != nil {
		return false, err
	}
	defer statement.Close()
	var id int
	err = statement.QueryRow(session).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
}

func GetAuthorFromSession(session string) (int, error) {
	statement, err := DB.Prepare("SELECT id FROM users WHERE session_id = ?")
	if err != nil {
		return 0, err
	}
	defer statement.Close()
	var id int
	err = statement.QueryRow(session).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
