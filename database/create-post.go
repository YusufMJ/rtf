package database

import "fmt"

func InsertPost(post_title, post_content string) {
	insertPostSQL := `INSERT INTO posts(post_title, post_content) VALUES (?, ?)`
	statement, err := DB.Prepare(insertPostSQL)
	if err != nil {
		fmt.Println(err.Error())
	}
	_, err = statement.Exec(post_title, post_content)
	if err != nil {
		fmt.Println(err.Error())
	}
}
