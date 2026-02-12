/*
Package database is the mIddleware between the app database and the code. All data (de)serialization (save/load) from a
persistent database are handled here. Database specific logic should never escape this package.

To use this package you need to apply migrations to the database if needed/wanted, connect to it (using the database
data source name from config), and then initialize an instance of AppDatabase from the DB connection.

For example, this code adds a parameter in `webapi` executable for the database data source name (add it to the
main.WebAPIConfiguration structure):

	DB struct {
		Filename string `conf:""`
	}

This is an example on how to migrate the DB and connect to it:

	// Start Database
	logger.Println("initializing database support")
	db, err := sql.Open("sqlite3", "./foo.db")
	if err != nil {
		logger.WithError(err).Error("error opening SQLite DB")
		return fmt.Errorf("opening SQLite: %w", err)
	}
	defer func() {
		logger.Debug("database stopping")
		_ = db.Close()
	}()

Then you can initialize the AppDatabase and pass it to the api package.
*/
package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

// AppDatabase is the high level interface for the DB
type AppDatabase interface {
	GetName() (string, error)
	SetName(name string) error

	DoLogin(username string, photo_url string) (*struct_types.User, error) // Returns "login" , "register" or "" if errors
	GetUserByUsername(username string) (*struct_types.User, error)
	GetUserById(Id int64) (*struct_types.User, error)
	SearchUsers(query string, userid int64) ([]*struct_types.User, error)
	SetMyUserName(userId int64, newUsername string) error
	SetMyPhoto(userId int64, photoURL string) error

	StartNewChat(userId1, userdId2 int64) (*struct_types.Chat, error)
	GetChatById(chatId int64) (*struct_types.Chat, error)
	GetMyConversations(userId int64) ([]*struct_types.ChatPreview, error)
	GetConversation(chatId int64) ([]*struct_types.Message, error)
	GetGroupMembers(chatId int64) ([]*struct_types.User, error)
	CreateGroup(name, photo_url string, memberIds []int64) (*struct_types.Chat, error)
	AddToGroup(chatId, userId int64) error
	RemoveGroupMember(chatId, userId int64) error
	UpdateGroupName(chatId int64, name string) error
	UpdateGroupIcon(chatId int64, icon string) error

	GetMessageById(messageId int64) (*struct_types.Message, error)
	SendMessage(chatId, senderId int64, content string, fileContent string, contentType string, isForwarded bool, replyTo *int64) (int64, error)
	DeleteMessage(messageId, chatId, userId int64) error
	MessageRead(chatId, userId int64) error
	ForwardMessage(messageId, sourceChatId, destChatId, senderId int64) (int64, error)

	CommentMessage(messageId, userId int64, emoji string) (int64, error)
	UncommentMessage(message_Id, user_Id, reactionId int64) error
	GetMessageReactions(messageId int64) ([]*struct_types.Reaction, error)

	Ping() error
}

type appdbimpl struct {
	c *sql.DB
}

// New returns a new instance of AppDatabase based on the SQLite connection `db`.
// `db` is required - an error will be returned if `db` is `nil`.
func New(db *sql.DB) (AppDatabase, error) {
	if db == nil {
		return nil, errors.New("database is required when building a AppDatabase")
	}

	// Check if table exists. If not, the database is empty, and we need to create the structure
	var tableName string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='users';`).Scan(&tableName)
	if errors.Is(err, sql.ErrNoRows) {
		tables := []string{

			`CREATE TABLE IF NOT EXISTS users (
		user_id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		photo_url TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`,

			`CREATE TABLE IF NOT EXISTS chats (
		chat_id INTEGER PRIMARY KEY AUTOINCREMENT,
		chat_type TEXT NOT NULL CHECK(chat_type IN ('private', 'group')),
		chat_name TEXT,
		group_icon TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`,

			`CREATE TABLE IF NOT EXISTS chat_members (
		chat_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_read_at DATETIME,
		PRIMARY KEY (chat_id, user_id),
		FOREIGN KEY (chat_id) REFERENCES chats(chat_id),
		FOREIGN KEY (user_id) REFERENCES users(user_id)
	);`,

			`CREATE TABLE IF NOT EXISTS messages (
		message_id INTEGER PRIMARY KEY AUTOINCREMENT,
		chat_id INTEGER NOT NULL,
		sender_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		file_content TEXT,
		content_type TEXT NOT NULL CHECK(content_type IN ('text', 'image')),
		sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		status TEXT DEFAULT 'received' CHECK(status IN ('received', 'read')),
		is_forwarded BOOLEAN DEFAULT '0',
		FOREIGN KEY (chat_id) REFERENCES chats(chat_id),
		FOREIGN KEY (sender_id) REFERENCES users(user_id)
	);`,

			`CREATE TABLE IF NOT EXISTS reactions (
		reaction_id INTEGER PRIMARY KEY AUTOINCREMENT,
		message_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		emoji TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(message_id, user_id, emoji),
		FOREIGN KEY (message_id) REFERENCES messages(message_id),
		FOREIGN KEY (user_id) REFERENCES users(user_id)
	);`,
			`CREATE TABLE IF NOT EXISTS message_receipts (
		receipt_id INTEGER PRIMARY KEY AUTOINCREMENT,
		message_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		read_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(message_id, user_id),
		FOREIGN KEY (message_id) REFERENCES messages(message_id),
		FOREIGN KEY (user_id) REFERENCES users(user_id)
	);`,
		}
		for _, table := range tables {
			_, err = db.Exec(table)
			if err != nil {
				return nil, fmt.Errorf("error creating table: %w", err)
			}
		}
	} else if err != nil {
		return nil, fmt.Errorf("error checking for existing tables: %w", err)
	}

	// Manual migration for existing tables (ignoring errors if columns exist)
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN is_forwarded BOOLEAN DEFAULT 0;")
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN file_content TEXT;")
	// Add reply_to column to support message replies
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN reply_to_message_id INTEGER;")
	// Create message_receipts if not exists (in case users/chats tables existed but this one didnt)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS message_receipts (
		receipt_id INTEGER PRIMARY KEY AUTOINCREMENT,
		message_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		read_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(message_id, user_id),
		FOREIGN KEY (message_id) REFERENCES messages(message_id),
		FOREIGN KEY (user_id) REFERENCES users(user_id)
	);`)

	appdbimpl := &appdbimpl{
		c: db,
	}

	return appdbimpl, nil
}

func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}
