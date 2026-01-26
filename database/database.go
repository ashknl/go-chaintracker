package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func InitDB() (*sql.DB, error) {
	ex, err := os.Executable()
	if err != nil {
		log.Fatalf("Failed to get executable path: %v", err)
	}
	dbPath := filepath.Join(filepath.Dir(ex), "database.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Create users table if it doesn't exist
	statement, err := db.Prepare("CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, username TEXT)")
	if err != nil {
		return nil, err
	}
	_, err = statement.Exec()
	if err != nil {
		return nil, err
	}
	_, err = statement.Exec()
	if err != nil {
		return nil, err
	}

	// Create channels table if it doesn't exist
	statement, err = db.Prepare("CREATE TABLE IF NOT EXISTS channels (id INTEGER PRIMARY KEY, channel_id TEXT)")
	if err != nil {
		return nil, err
	}
	_, err = statement.Exec()
	if err != nil {
		return nil, err
	}

	return db, nil
}

func SetChannel(db *sql.DB, channelID string) error {
	// Clear the table first
	_, err := db.Exec("DELETE FROM channels")
	if err != nil {
		return err
	}
	statement, err := db.Prepare("INSERT INTO channels (channel_id) VALUES (?)")
	if err != nil {
		return err
	}
	_, err = statement.Exec(channelID)
	if err != nil {
		return err
	}
	return nil
}

func GetChannel(db *sql.DB) (string, error) {
	rows, err := db.Query("SELECT channel_id FROM channels")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var channelID string
	if rows.Next() {
		if err := rows.Scan(&channelID); err != nil {
			return "", err
		}
	}
	return channelID, nil
}

func RemoveChannel(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM channels")
	if err != nil {
		return err
	}
	return nil
}

func AddUser(db *sql.DB, username string) error {
	statement, err := db.Prepare("INSERT INTO users (username) VALUES (?)")
	if err != nil {
		return err
	}
	_, err = statement.Exec(username)
	if err != nil {
		return err
	}
	return nil
}

func GetUsers(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT username FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return nil, err
		}
		users = append(users, username)
	}
	return users, nil
}

func DeleteUser(db *sql.DB, username string) error {
	statement, err := db.Prepare("DELETE FROM users WHERE username = ?")
	if err != nil {
		return err
	}
	_, err = statement.Exec(username)
	if err != nil {
		return err
	}
	return nil
}
