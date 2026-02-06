package database

import (
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) GetGroupMembers(chatId int64) ([]*struct_types.User, error) {
	rows, err := db.c.Query("SELECT u.user_id, u.username, u.photo_url FROM users u JOIN chat_members cm ON u.user_id = cm.user_id WHERE cm.chat_id = ?", chatId)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

	var members []*struct_types.User
	for rows.Next() {
		var user struct_types.User
		if err := rows.Scan(&user.User_Id, &user.Username, &user.Photo_url); err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
		members = append(members, &user)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("Row iteration error: %w", err)
	}

	return members, nil
}

func (db *appdbimpl) CreateGroup(name, photo_url string, memberIds []int64) (*struct_types.Chat, error) {
	chat, err := db.c.Exec("INSERT INTO chats (chat_type, chat_name, group_icon, created_at) VALUES (?, ?, ?, datetime('now'))", "group", name, photo_url)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	chatId, err := chat.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

	for _, memberId := range memberIds {
		_, err := db.c.Exec("INSERT INTO chat_members (chat_id, user_id) VALUES (?, ?)", chatId, memberId)
		if err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
	}
	return db.GetChatById(chatId)
}

func (db *appdbimpl) AddToGroup(chatId, userId int64) error {
	_, err := db.c.Exec("INSERT INTO chat_members (chat_id, user_id) VALUES (?, ?)", chatId, userId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	return nil
}

func (db *appdbimpl) RemoveGroupMember(chatId, userId int64) error {
	_, err := db.c.Exec("DELETE FROM chat_members WHERE chat_id = ? AND user_id = ?", chatId, userId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	return nil
}

func (db *appdbimpl) UpdateGroupName(chatId int64, name string) error {

	_, err := db.c.Exec("UPDATE chats SET chat_name = ? WHERE chat_id = ?", name, chatId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}

	return nil
}

func (db *appdbimpl) UpdateGroupIcon(chatId int64, icon string) error {

	_, err := db.c.Exec("UPDATE chats SET group_icon = ? WHERE chat_id = ?", icon, chatId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}

	return nil
}
