package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) SendMessage(chatId, senderId int64, content string, fileContent string, contentType string, isForwarded bool, replyTo *int64) (int64, error) {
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
	result, err := db.c.Exec("INSERT INTO messages (chat_id, sender_id, content, file_content, content_type, is_forwarded, reply_to_message_id) VALUES (?, ?, ?, ?, ?, ?, ?)", chatId, senderId, content, fileContent, contentType, isForwarded, replyTo)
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
	// 1. Insert receipts for all messages in this chat NOT sent by the current user
	_, err := db.c.Exec(`
		INSERT OR IGNORE INTO message_receipts (message_id, user_id)
		SELECT message_id, ?
		FROM messages
		WHERE chat_id = ? AND sender_id != ?
	`, userId, chatId, userId)
	if err != nil {
		return fmt.Errorf("Database error inserting receipts: %w", err)
	}

	// 2. Update status to 'read' for messages where receipt count equals recipient count
	// Recipient count = (Total Chat Members) - 1 (The Sender)
	_, err = db.c.Exec(`
		UPDATE messages
		SET status = 'read'
		WHERE chat_id = ? 
		  AND status = 'received'
		  AND (
			  SELECT COUNT(*) 
			  FROM message_receipts 
			  WHERE message_receipts.message_id = messages.message_id
		  ) >= (
			  (SELECT COUNT(*) FROM chat_members WHERE chat_members.chat_id = messages.chat_id) - 1
		  )
	`, chatId)
	if err != nil {
		return fmt.Errorf("Database error updating message status: %w", err)
	}

	return nil
}
func (db *appdbimpl) ForwardMessage(messageId, sourceChatId, destChatId, senderId int64) (int64, error) {
	var content, contentType string
	var fileContent sql.NullString
	// Assuming you updated the schema to support file_content retrieval if forwarding keeps it
	err := db.c.QueryRow("SELECT content, content_type, file_content FROM messages WHERE message_id = ? AND chat_id = ?", messageId, sourceChatId).Scan(&content, &contentType, &fileContent)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	newMessageId, err := db.SendMessage(destChatId, senderId, content, fileContent.String, contentType, true, nil)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}

	return newMessageId, nil
}
func (db *appdbimpl) GetMessageById(messageId int64) (*struct_types.Message, error) {
	var message struct_types.Message
	var fileContent sql.NullString
	var replyTo sql.NullInt64
	var photoURL sql.NullString
	err := db.c.QueryRow("SELECT m.message_id, m.chat_id, u.username, u.photo_url, m.content, m.file_content, m.content_type, m.sent_at, m.status, m.is_forwarded, m.reply_to_message_id FROM messages m JOIN users u on u.user_id = m.sender_id WHERE m.message_id = ?", messageId).
		Scan(&message.Message_Id, &message.Chat_Id, &message.Sender, &photoURL, &message.Content, &fileContent, &message.Content_Type, &message.Sent_At, &message.Status, &message.IsForwarded, &replyTo)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Not found") // Message not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	if fileContent.Valid {
		message.File_Content = fileContent.String
	}
	if photoURL.Valid {
		message.Photo_url = photoURL.String
	}
	if replyTo.Valid {
		id := replyTo.Int64
		message.Reply_To_Message_Id = &id
	}
	return &message, nil
}
