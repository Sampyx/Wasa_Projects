package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) SendMessage(chatId, senderId int64, content, contentType string, isForwarded int) (int64, error) {
	/* user, err := db.GetUserById(senderId)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	} */
	members, err := db.GetGroupMembers(chatId)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	isMember := false
	for _, member := range members {
		if member.User_Id == senderId {
			isMember = true
			break
		}
	}
	if !isMember {
		return 0, fmt.Errorf("User is not a member of the chat")
	}
	// change to sender instead of senderId
	result, err := db.c.Exec("INSERT INTO messages (chat_id, sender_id, content, content_type, isforwarded) VALUES (?, ?, ?, ?, ?)", chatId, senderId, content, contentType, isForwarded)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	messageId, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	return messageId, nil
}

func (db *appdbimpl) DeleteMessage(messageId, chatId, userId int64) error {
	msg, err := db.GetMessageById(messageId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	user, err := db.GetUserById(userId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	if user.Username != msg.Sender {
		return fmt.Errorf("User is not the sender of the message")
	}

	result, err := db.c.Exec("UPDATE messages SET content = '🚫 This message was deleted' WHERE message_id = ? AND chat_id = ?", messageId, chatId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("Message not found or not deleted")
	}
	return nil
}
func (db *appdbimpl) MessageRead(chatId, userId int64) error {

	result, err := db.c.Exec("UPDATE chat_members SET last_read = CURRENT_TIMESTAMP WHERE chat_id = ? AND user_id = ?", chatId, userId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("Error getting rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("No rows updated - chatId: %d, userId: %d (check if messages exist with sender_id != %d)", chatId, userId, userId)
	}

	return nil
}
func (db *appdbimpl) ForwardMessage(messageId, sourceChatId, destChatId, senderId int64) (int64, error) {
	var content, contentType string
	err := db.c.QueryRow("SELECT content, content_type FROM messages WHERE message_id = ? AND chat_id = ?", messageId, sourceChatId).Scan(&content, &contentType)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	newMessageId, err := db.SendMessage(destChatId, senderId, content, contentType, 1)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	return newMessageId, nil
}
func (db *appdbimpl) GetMessageById(messageId int64) (*struct_types.Message, error) {
	var message struct_types.Message
	err := db.c.QueryRow("SELECT m.message_id, m.chat_id, u.username, u.photo_url, m.content, m.content_type, m.sent_at, m.status, m.isforwarded FROM messages m JOIN users u on u.user_id = m.sender_id WHERE m.message_id = ?", messageId).
		Scan(&message.Message_Id, &message.Chat_Id, &message.Sender, &message.Photo_url, &message.Content, &message.Content_Type, &message.Sent_At, &message.Status, &message.IsForwarded)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Not found") // Message not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	return &message, nil
}
