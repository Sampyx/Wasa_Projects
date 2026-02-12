package database

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) GetChatById(chatId int64) (*struct_types.Chat, error) {
	query := "SELECT chat_id, chat_type, chat_name, group_icon, created_at FROM chats WHERE chat_id = ?"
	chat := &struct_types.Chat{}

	var chatName, groupIcon sql.NullString
	err := db.c.QueryRow(query, chatId).Scan(&chat.Chat_Id, &chat.Chat_Type, &chatName, &groupIcon, &chat.Created_At)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Not found") // Chat not found
		}
		return nil, fmt.Errorf("Database error: %w", err)
	}
	if chatName.Valid {
		chat.Chat_Name = chatName.String
	}
	if groupIcon.Valid {
		chat.Group_Icon = groupIcon.String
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

	messageQuery := "SELECT m.message_id, m.chat_id, u.username, u.photo_url, m.content, m.file_content, m.content_type, m.sent_at , m.status, m.is_forwarded, m.reply_to_message_id FROM messages m INNER JOIN users u on u.user_id = m.sender_id WHERE m.chat_id = ? ORDER BY m.sent_at ASC"
	msgRows, err := db.c.Query(messageQuery, chatId)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return chat, nil // No messages found, return chat without messages
		}

		return nil, fmt.Errorf("Database error: %w", err)
	}
	defer msgRows.Close()

	var messages []*struct_types.Message
	var fileContent sql.NullString
	var replyTo sql.NullInt64

	for msgRows.Next() {
		var msg struct_types.Message
		if err := msgRows.Scan(&msg.Message_Id, &msg.Chat_Id, &msg.Sender, &msg.Photo_url, &msg.Content, &fileContent, &msg.Content_Type, &msg.Sent_At, &msg.Status, &msg.Is_Forwarded, &replyTo); err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
		if fileContent.Valid {
			msg.File_Content = fileContent.String
		}
		// If this message replies to another, fetch a small preview
		if replyTo.Valid {
			if rm, err := db.GetMessageById(replyTo.Int64); err == nil {
				id := replyTo.Int64
				msg.Reply_To_Message_Id = &id
				msg.Reply_To_Content = &rm.Content
				msg.Reply_To_Content_Type = &rm.Content_Type
				msg.Reply_To_Sender = &rm.Sender
			}
		}
		messages = append(messages, &msg)
	}
	chat.Messages = messages
	if msgRows.Err() != nil {
		return nil, fmt.Errorf("Row iteration error: %w", err)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("Row iteration error: %w", err)
	}
	return chat, nil
}

func (db *appdbimpl) StartNewChat(userId1, userId2 int64) (*struct_types.Chat, error) {

	if userId1 == userId2 || userId1 <= 0 || userId2 <= 0 {
		return nil, errors.New("Cannot start a chat with oneself")
	}
	queryCheck := `SELECT c.chat_id
					FROM chats c
					JOIN chat_members m1 ON c.chat_id = m1.chat_id
					JOIN chat_members m2 ON c.chat_id = m2.chat_id
					WHERE c.chat_type = 'private'
 					AND m1.user_id = ?
  					AND m2.user_id = ?`

	var chatId int64

	if err := db.c.QueryRow(queryCheck, userId1, userId2).Scan(&chatId); err == nil && chatId != 0 {
		return db.GetChatById(chatId)
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("Database error: %w", err)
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

	query := `SELECT
    c.chat_id,
    u.username AS display_name,
    u.photo_url AS display_icon,
	c.chat_type as type ,
    m.content AS last_message,
    u2.username as sender,
	m.content_type AS content_type,
    MAX(m.sent_at) AS last_sent_at
FROM chats c
JOIN chat_members cm1 ON c.chat_id = cm1.chat_id
JOIN chat_members cm2 ON c.chat_id = cm2.chat_id
JOIN users u ON cm2.user_id = u.user_id
LEFT JOIN messages m ON c.chat_id = m.chat_id
LEFT JOIN users u2 ON u2.user_id = m.sender_id
WHERE c.chat_type = 'private'
  AND cm1.user_id = ?
  AND cm2.user_id <> ?
GROUP BY c.chat_id

UNION ALL

SELECT
    c.chat_id,
    c.chat_name AS display_name,
    c.group_icon AS display_icon,
	c.chat_type as type ,
    m.content AS last_message,
	u.username as sender,
	m.content_type AS content_type,
    MAX(m.sent_at) AS last_sent_at
FROM chats c
JOIN chat_members cm ON c.chat_id = cm.chat_id
LEFT JOIN messages m ON c.chat_id = m.chat_id
LEFT JOIN users u ON u.user_id = m.sender_id
WHERE c.chat_type = 'group'
  AND cm.user_id = ?
GROUP BY c.chat_id
ORDER BY last_sent_at DESC;`

	rows, err := db.c.Query(query, userId, userId, userId)

	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}

	defer rows.Close()

	var chats []*struct_types.ChatPreview
	var last_message sql.NullString
	var last_sent_at sql.NullString
	var content_type sql.NullString
	var sender sql.NullString

	for rows.Next() {
		var chat struct_types.ChatPreview
		err := rows.Scan(&chat.Chat_Id, &chat.Chat_Name, &chat.Photo_url, &chat.Chat_Type, &last_message, &sender, &content_type, &last_sent_at)
		if err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
		if last_message.Valid {
			chat.Last_Message = last_message.String
			chat.Last_Sent_At = last_sent_at.String
			chat.Content_Type = content_type.String
			chat.Sender = sender.String
		}

		chats = append(chats, &chat)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("Row iteration error: %w", err)
	}
	sort.Slice(chats, func(i, j int) bool {
		return chats[i].Last_Sent_At > chats[j].Last_Sent_At
	})

	return chats, nil
}

func (db *appdbimpl) GetConversation(chatId int64) ([]*struct_types.Message, error) {

	dbChat, err := db.GetChatById(chatId)
	if err != nil {
		return nil, err
	}

	var messages []*struct_types.Message
	for i, message := range dbChat.Messages {
		reactions, err := db.GetMessageReactions(message.Message_Id)
		if err != nil {
			return nil, err
		}
		var reactionsList []*struct_types.Reaction
		for _, reaction := range reactions {
			reactionsList = append(reactionsList, &struct_types.Reaction{
				Reaction_Id: reaction.Reaction_Id,
				Message_Id:  reaction.Message_Id,
				Username:    reaction.Username,
				Emoji:       reaction.Emoji,
			})
		}

		dbChat.Messages[i].Reactions = reactionsList
		messages = append(messages, dbChat.Messages[i])
	}

	return messages, nil
}
