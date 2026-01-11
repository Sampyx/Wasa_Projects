package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) GetChatById(chatId int64) (*struct_types.Chat, error) {
	query := "SELECT chats.chat_id, chats.chat_type, chats.chat_name, chats.group_icon, chats.created_at FROM chats WHERE chat_id = ?"
	chat := &struct_types.Chat{}

	err := db.c.QueryRow(query, chatId).Scan(&chat.Chat_Id, &chat.Chat_Type, &chat.Chat_Name, &chat.Group_Icon, &chat.Created_At)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Not found") // Chat not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	// Get members
	memberQuery := "SELECT user_id FROM chat_members WHERE chat_id = ?"
	rows, err := db.c.Query(memberQuery, chatId)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	defer rows.Close()
	var members []int64
	for rows.Next() {
		var userId int64
		if err := rows.Scan(&userId); err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
		members = append(members, userId)
	}
	chat.Members = members
	return chat, nil
}
func (db *appdbimpl) StartNewChat(userId1, userId2 int64) (*struct_types.Chat, error) {

	if userId1 == userId2 {
		return nil, errors.New("Cannot start a chat with oneself")
	}
	// 1. Check if a chat between these two users already exists
	queryCheck := `SELECT *
					FROM chats c
					JOIN chat_members m1 ON c.chat_id = m1.chat_id
					JOIN chat_members m2 ON c.chat_id = m2.chat_id
					WHERE c.chat_type = 'private'
 					AND m1.user_id = ?
  					AND m2.user_id = ?`

	var chatId int64

	err := db.c.QueryRow(queryCheck, userId1, userId2).Scan(&chatId)

	if err == nil && chatId != 0 {
		return db.GetChatById(chatId)
	}

	newChat, err := db.c.Exec("INSERT INTO chats (chat_type) Values ('private')")
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	chatID, err := newChat.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	_, err = db.c.Exec("INSERT INTO chat_members (chat_id, user_id) VALUES (?, ?), (?, ?)", chatID, userId1, chatID, userId2)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	return db.GetChatById(chatID)
}

func (db *appdbimpl) GetMyConversations(userId int64) ([]*struct_types.ChatPreview, error) {
	query := `SELECT c.chat_id, c.chat_name, c.group_icon, m.last_message, m.last_sent_at 
			  FROM chats c
			  JOIN chat_members cm ON c.chat_id = cm.chat_id
			  LEFT JOIN (
				  SELECT chat_id, content AS last_message, sent_at AS last_sent_at
				  FROM messages
				  WHERE (chat_id, sent_at) IN (
					  SELECT chat_id, MAX(sent_at)
					  FROM messages
					  GROUP BY chat_id
				  )
			  ) m ON c.chat_id = m.chat_id
			  WHERE cm.user_id = ?
			  ORDER BY m.last_sent_at DESC;`
	rows, err := db.c.Query(query, userId)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

}
