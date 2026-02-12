package database

/*
This package defines the AppDatabase interface for interacting with the database.
It includes methods for managing users, chats, messages, and reactions.
*/
import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) GetUserById(id int64) (*struct_types.User, error) {

	query := "SELECT user_id, username, photo_url FROM users WHERE user_id = ?"
	user := &struct_types.User{}

	err := db.c.QueryRow(query, id).Scan(&user.User_Id, &user.Username, &user.Photo_url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Not found") // User not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	return user, nil
}

func (db *appdbimpl) SearchUsers(queryStr string, userid int64) ([]*struct_types.User, error) {
	query := "SELECT user_id, username, photo_url FROM users WHERE username LIKE ? AND user_id != ?;"
	queryStrWildcard := "%" + queryStr + "%"
	rows, err := db.c.Query(query, queryStrWildcard, userid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("User not found") // No users found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}

	defer rows.Close()
	var users []*struct_types.User

	for rows.Next() {
		user := &struct_types.User{}
		if err := rows.Scan(&user.User_Id, &user.Username, &user.Photo_url); err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

	return users, nil
}

func (db *appdbimpl) GetUserByUsername(username string) (*struct_types.User, error) {
	query := "SELECT user_id, username, photo_url FROM users WHERE username = ?"
	user := &struct_types.User{}
	err := db.c.QueryRow(query, username).Scan(&user.User_Id, &user.Username, &user.Photo_url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	return user, nil
}
func (db *appdbimpl) DoLogin(username string, photo_url string) (*struct_types.User, error) {

	user, err := db.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}

	if user != nil {
		// If a photo URL is provided and the user already exists, update it.
		if photo_url != "" && user.Photo_url != photo_url {
			_, err := db.c.Exec("UPDATE users SET photo_url = ? WHERE user_id = ?", photo_url, user.User_Id)
			if err != nil {
				return nil, fmt.Errorf("Database error: %w", err)
			}
			user.Photo_url = photo_url
		}
		return user, nil

	}
	// User not found, create new user
	newUser := &struct_types.User{
		Username:  username,
		Photo_url: photo_url,
	}
	if username == "" {
		return nil, fmt.Errorf("Username required for registration")
	}

	result, err := db.c.Exec("INSERT INTO users (username, photo_url) VALUES (?, ?)", newUser.Username, newUser.Photo_url)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

	newUser.User_Id, err = result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

	return newUser, nil
}

func (db *appdbimpl) SetMyUserName(userId int64, newUsername string) error {

	_, err := db.c.Exec("UPDATE users SET username = ? WHERE user_id = ?", newUsername, userId)

	if err != nil {

		// Check if the error is because the username is already taken (UNIQUE constraint violation)

		if strings.Contains(err.Error(), "UNIQUE") {
			return fmt.Errorf("Username '%s' is already taken", newUsername)
		}
		return fmt.Errorf("database error: %w", err)
	}

	return err
}

func (db *appdbimpl) SetMyPhoto(userId int64, photoURL string) error {

	_, err := db.c.Exec("UPDATE users SET photo_url = ? WHERE user_id = ?", photoURL, userId)

	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}

	return nil
}
