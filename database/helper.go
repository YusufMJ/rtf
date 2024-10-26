package database

import (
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
