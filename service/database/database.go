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
	// Users
	DoLogin(username string, photo_url string) (*struct_types.User, bool, error) //Do login true, false if new user created

	GetUserByUsername(username string) (*struct_types.User, error)
	GetUserById(Id int64) (*struct_types.User, error)
	SearchUsers(query string) ([]*struct_types.User, error)
	SetMyUserName(userId int64, newUsername string) error
	SetMyPhoto(userId int64, photoURL string) error

	// Chats
	StartNewChat(userId1, userdId2 int64) (int64, error) // returns chatId
	GetChatById(chatId int64) (*struct_types.Chat, error)

	GetMyConversations(userId int64) ([]*struct_types.ChatPreview, error)
	GetConversation(chatId int64) ([]*struct_types.Message, error)
	CreatePrivateChat(userId int64) (*struct_types.Chat, error)
	CreateGroup(name string, memberIds []int64) (*struct_types.Chat, error)
	GetUserChats(userId int64) ([]*struct_types.Chat, error)
	AddToGroup(chatId, userId int64) error
	RemoveGroupMember(chatId, userId int64) error
	UpdateGroupName(chatId int64, name string) error
	UpdateGroupIcon(chatId int64, icon string) error

	// Messages
	SendMessage(chatId, senderId int64, content, contentType string) (int64, error)

	DeleteMessage(messageId, chatId int64) error
	MessageRead(messageId, userId int64) error
	ForwardMessage(messageId, sourceChatId int64, destChatId int64) (int64, error)

	// Reactions
	CommentMessage(messageId, chatId, userId int64, emoji string) (int64, error)
	UncommentMessage(message_Id, chat, Id, reactionId int64) error
	GetMessageReactions(messageId int64) ([]struct_types.Reaction, error)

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
    user_Id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    photo_url TEXT NOT NULL
);`,
			`CREATE TABLE IF NOT EXISTS chats (
    chat_Id INTEGER PRIMARY KEY AUTOINCREMENT,
    chat_type TEXT NOT NULL CHECK(chat_type IN ('private', 'group')),
    chat_name TEXT,
    group_icon TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`,
			`CREATE TABLE IF NOT EXISTS chat_members (
    chat_Id INTEGER NOT NULL,
    user_Id INTEGER NOT NULL,
    joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (chat_Id, user_Id),
    FOREIGN KEY (chat_Id) REFERENCES chats(chat_Id),
    FOREIGN KEY (user_Id) REFERENCES users(user_Id)
);`,
			`CREATE TABLE IF NOT EXISTS messages (
    message_Id INTEGER PRIMARY KEY AUTOINCREMENT,
    chat_Id INTEGER NOT NULL,
    sender_Id INTEGER NOT NULL,
    content TEXT NOT NULL,
    content_type TEXT NOT NULL CHECK(content_type IN ('text', 'image')),
    sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status TEXT DEFAULT 'sent' CHECK(status IN ('sent', 'received', 'read')),
    FOREIGN KEY (chat_Id) REFERENCES chats(chat_Id),
    FOREIGN KEY (sender_Id) REFERENCES users(user_Id)
);`,
			`CREATE TABLE IF NOT EXISTS reactions (
    reaction_Id INTEGER PRIMARY KEY AUTOINCREMENT,
    message_Id INTEGER NOT NULL,
    user_Id INTEGER NOT NULL,
    emoji TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(message_Id, user_Id, emoji),
    FOREIGN KEY (message_Id) REFERENCES messages(message_Id),
    FOREIGN KEY (user_Id) REFERENCES users(user_Id)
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

	appdbimpl := &appdbimpl{
		c: db,
	}

	return appdbimpl, nil
}

func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}
