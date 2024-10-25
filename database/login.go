package database

import "fmt"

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
