package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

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
	// createUserTable()
	// createPostTable()
	err = loadSchema("database/schema.sql")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Schema Loaded successfully")
}

func loadSchema(filename string) error {
	schema, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	_, err = DB.Exec(string(schema))
	return err
}
