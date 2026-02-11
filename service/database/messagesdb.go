package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) SendMessage(chatId, senderId int64, content, contentType string) (int64, error) {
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
	result, err := db.c.Exec("INSERT INTO messages (chat_id, sender_id, content, content_type) VALUES (?, ?, ?, ?)", chatId, senderId, content, contentType)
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
	tx, err := db.c.Begin()
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Insert per-user read entries for messages in the chat where reader is not the sender
	_, err = tx.Exec("INSERT OR IGNORE INTO message_reads (message_id, user_id) SELECT message_id, ? FROM messages WHERE chat_id = ? AND sender_id != ?", userId, chatId, userId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}

	// For each message that is still 'received', check if all other members have read it and mark as read
	rows, err := tx.Query("SELECT message_id, sender_id FROM messages WHERE chat_id = ? AND status = 'received'", chatId)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var messageId int64
		var senderId int64
		if err := rows.Scan(&messageId, &senderId); err != nil {
			return fmt.Errorf("Database error: %w", err)
		}

		var needed int64
		if err := tx.QueryRow("SELECT COUNT(*) FROM chat_members WHERE chat_id = ? AND user_id != ?", chatId, senderId).Scan(&needed); err != nil {
			return fmt.Errorf("Database error: %w", err)
		}

		var readCount int64
		if err := tx.QueryRow("SELECT COUNT(*) FROM message_reads WHERE message_id = ?", messageId).Scan(&readCount); err != nil {
			return fmt.Errorf("Database error: %w", err)
		}

		if needed > 0 && readCount >= needed {
			if _, err := tx.Exec("UPDATE messages SET status = 'read' WHERE message_id = ?", messageId); err != nil {
				return fmt.Errorf("Database error: %w", err)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("Database error: %w", err)
	}

	if err := tx.Commit(); err != nil {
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

	// Mark the forwarded flag on the newly created message so UI can indicate it
	_, err = db.c.Exec("UPDATE messages SET forwarded = 1 WHERE message_id = ?", newMessageId)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	return newMessageId, nil
}
func (db *appdbimpl) GetMessageById(messageId int64) (*struct_types.Message, error) {
	var message struct_types.Message
	err := db.c.QueryRow("SELECT m.message_id, m.chat_id, u.username, m.content, m.content_type, m.sent_at, m.status, m.forwarded FROM messages m JOIN users u on u.user_id = m.sender_id WHERE m.message_id = ?", messageId).
		Scan(&message.Message_Id, &message.Chat_Id, &message.Sender, &message.Content, &message.Content_Type, &message.Sent_At, &message.Status, &message.Forwarded)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Not found") // Message not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	return &message, nil
}
