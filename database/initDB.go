package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func init() {
	var err error
	DB, err = sql.Open("sqlite3", "marwa.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	createUserTable()
	createPostTable()
}

func createUserTable() {
	createStudentTableSQL := `CREATE TABLE IF NOT EXISTS users (
		"id" integer NOT NULL PRIMARY KEY AUTOINCREMENT,		
		"nick" TEXT,
		"first_name" TEXT,
		"last_name" TEXT,
		"email" TEXT,
		"age" INTEGER,
		"gender" TEXT,
		"password" TEXT
	  );`

	statement, err := DB.Prepare(createStudentTableSQL)
	if err != nil {
		log.Fatal(err.Error())
	}
	statement.Exec()
	_, err = statement.Exec()
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("user table created")
}

func createPostTable() {
	createPostTableSQL := `CREATE TABLE IF NOT EXISTS posts (
		"id" integer NOT NULL PRIMARY KEY AUTOINCREMENT,
		"post_title" TEXT,
		"post_content" TEXT
	  );`

	statement, err := DB.Prepare(createPostTableSQL)
	if err != nil {
		log.Fatal(err.Error())
	}
	statement.Exec()
	_, err = statement.Exec()
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("post table created")
}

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

func IsRegistered(nameOrEmail, password string) bool {
	rows, err := DB.Query("SELECT id, nick, password FROM users WHERE (nick = ? OR email = ?) AND password = ?", nameOrEmail, nameOrEmail, password)
	if err != nil {
		fmt.Println(err.Error())
	}
	defer rows.Close()

	return rows.Next()
}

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

func GetPosts() ([]Post, error) {
	rows, err := DB.Query("SELECT id, post_title, post_content FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.PostTitle, &post.PostContent); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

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
