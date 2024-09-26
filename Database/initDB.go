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
	DB, err = sql.Open("sqlite3", "marwa.db") //not clear on what is needed for the user and password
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
	  );` // SQL Statement for Create Table

	statement, err := DB.Prepare(createStudentTableSQL) // Prepare SQL Statement
	if err != nil {
		log.Fatal(err.Error())
	}
	statement.Exec() // Execute SQL Statements
	_, err = statement.Exec()
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("user table created")
}

func InsertUser(nickname, firstname, lastname, email, age, gender, password string) {
	insertUserSQL := `INSERT INTO users(nick, first_name, last_name, email, age, gender, password) VALUES (?, ?, ?, ?, ?, ?, ?)`
	statement, err := DB.Prepare(insertUserSQL) // Prepare statement.
	// This is good to avoid SQL injections
	if err != nil {
		log.Fatalln(err.Error())
	}
	_, err = statement.Exec(nickname, firstname, lastname, email, age, gender, password)
	if err != nil {
		log.Fatalln(err.Error())
	}
}

func IsRegistered(nickname, password string) bool {
	rows, err := DB.Query("SELECT id, nick, password FROM users WHERE nick = ? AND password = ?", nickname, password)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	// Check if the query returned any rows
	return rows.Next() 
}

func GetAllNicks() []string {
	rows, err := DB.Query("SELECT id, nick FROM users")
	if err != nil {
		log.Fatal(err)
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

func createPostTable() {
	createPostTableSQL := `CREATE TABLE IF NOT EXISTS posts (
		"id" integer NOT NULL PRIMARY KEY AUTOINCREMENT,
		"post_title" TEXT,
		"post_content" TEXT
	  );` // SQL Statement for Create Table

	statement, err := DB.Prepare(createPostTableSQL) // Prepare SQL Statement
	if err != nil {
		log.Fatal(err.Error())
	}
	statement.Exec() // Execute SQL Statements
	_, err = statement.Exec()
	if err != nil {
		log.Fatalln(err.Error())
	}
	log.Println("user table created")
}

func InsertPost(post_title, post_content string) {
	insertPostSQL := `INSERT INTO posts(post_title, post_content) VALUES (?, ?)`
	statement, err := DB.Prepare(insertPostSQL) 
	if err != nil {
		log.Fatalln(err.Error())
	}
	_, err = statement.Exec(post_title, post_content)
	if err != nil {
		log.Fatalln(err.Error())
	}
}

