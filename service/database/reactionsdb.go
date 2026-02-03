package database

import (
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func (db *appdbimpl) CommentMessage(messageId, userId int64, emoji string) (int64, error) {
	var reactions []*struct_types.Reaction
	reactions, err := db.GetMessageReactions(messageId)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	for _, reaction := range reactions {
		User, err := db.GetUserByUsername(reaction.Username)
		if err != nil {
			return 0, fmt.Errorf("Database error: %w", err)
		}
		switch true {
		case reaction.Username == User.Username && reaction.Emoji == emoji:
			return 0, fmt.Errorf("User has already reacted with this emoji")
		case reaction.Username == User.Username && reaction.Emoji != emoji:
			_, err := db.c.Exec("UPDATE reactions SET emoji = ? WHERE message_id = ? AND user_id = ?", emoji, messageId, User.User_Id)
			if err != nil {
				return 0, fmt.Errorf("Database error: %w", err)
			}
		default:
			continue
		}
	}

	result, err := db.c.Exec("INSERT INTO reactions (message_id, user_id, emoji) VALUES (?, ?, ?)", messageId, userId, emoji)
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	reactionId, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("Database error: %w", err)
	}
	return reactionId, nil
}

func (db *appdbimpl) UncommentMessage(message_Id, user_Id, reactionId int64) error {
	_, err := db.c.Exec("DELETE FROM reactions WHERE reaction_id = ? AND message_id = ? AND user_id = ?", reactionId, message_Id, user_Id)
	if err != nil {
		return fmt.Errorf("Database error: %w", err)
	}
	return nil
}
func (db *appdbimpl) GetMessageReactions(messageId int64) ([]*struct_types.Reaction, error) {
	query := `
SELECT r.reaction_id, m.message_id, u.username, r.emoji 
FROM reactions r
join messages m on m.message_id = r.message_id
join users u on u.user_id = r.user_id
WHERE r.message_id = ?;`
	rows, err := db.c.Query(query, messageId)
	if err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	defer rows.Close()
	var reactions []*struct_types.Reaction
	for rows.Next() {
		var reaction struct_types.Reaction
		if err := rows.Scan(&reaction.Reaction_Id, &reaction.Message_Id, &reaction.Username, &reaction.Emoji); err != nil {
			return nil, fmt.Errorf("Database error: %w", err)
		}
		reactions = append(reactions, &reaction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Database error: %w", err)
	}
	return reactions, nil
}
