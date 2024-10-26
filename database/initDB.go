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
		log.Fatal(err)
	}
	// createUserTable()
	// createPostTable()
	err = loadSchema("database/schema.sql")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Schema Loaded successfully")
}
