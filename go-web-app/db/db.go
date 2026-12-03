package db

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func InitDB() {

	var err error
	db, err = sql.Open("sqlite3", "apidb")

	if err != nil {
		panic("Could not connect to database.")
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	createTables()
}

func createTables() {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		name TEXT NOT NULL,
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := db.Exec(createUsersTable)
	if err != nil {
		panic("Could not create users table.")
	}

	createProfilesTable := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		avatar TEXT NOT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id)
	)
	`
	_, err = db.Exec(createProfilesTable)
	if err != nil {
		panic("Could not create profiles table.")
	}

}

func ConnectToDatabase(name string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
