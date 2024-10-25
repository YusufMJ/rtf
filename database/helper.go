package database

import "fmt"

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
