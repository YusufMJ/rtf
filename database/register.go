package database

import "fmt"

func InsertUser(nickname, firstname, lastname, email, age, gender, password string) {
	insertUserSQL := `INSERT INTO users(nick, first_name, last_name, email, age, gender, password) VALUES (?, ?, ?, ?, ?, ?, ?)`
	statement, err := DB.Prepare(insertUserSQL)
	if err != nil {
		fmt.Println(err.Error())
	}
	_, err = statement.Exec(nickname, firstname, lastname, email, age, gender, password)
	if err != nil {
		fmt.Println(err.Error())
	}
}
