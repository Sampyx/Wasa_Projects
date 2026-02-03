package database

import (
	"fmt"
)

func (db *appdbimpl) SendMessage(chatId, senderId int64, content, contentType string) (int64, error) {
	user, err := db.GetUserById(senderId)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	// change to sender instead of senderId
	result, err := db.c.Exec("INSERT INTO messages (chat_id, sender_id, content, content_type, status) VALUES (?, ?, ?, ?, ?)", chatId, user.Username, content, contentType, "sent")
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	messageId, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	return messageId, nil
}

func (db *appdbimpl) DeleteMessage(messageId, chatId int64) error {
	_, err := db.c.Exec("DELETE FROM messages WHERE message_id = ? AND chat_id = ?", messageId, chatId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	return nil
}

func (db *appdbimpl) MessageRead(messageId int64) error {
	_, err := db.c.Exec("UPDATE messages SET status = 'read' WHERE message_id = ?", messageId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	return nil
}
func (db *appdbimpl) ForwardMessage(messageId, sourceChatId, destChatId, senderId int64) (int64, error) {
	var content, contentType string
	err := db.c.QueryRow("SELECT content, content_type FROM messages WHERE message_id = ? AND chat_id = ?", messageId, sourceChatId).Scan(&content, &contentType)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	newMessageId, err := db.SendMessage(destChatId, senderId, content, contentType)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	return newMessageId, nil
}
