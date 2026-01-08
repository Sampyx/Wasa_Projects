package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

type Message struct {
	Message_Id   int64      `json:"Message_Id"`
	Chat_Id      int64      `json:"Chat_Id"`
	Sender       string     `json:"Sender"`
	Content      string     `json:"Content"`
	Content_Type string     `json:"Content_Type"`
	Sent_At      string     `json:"Sent_At"`
	Status       string     `json:"Status"`
	Reactions    []Reaction `json:"Reactions"`
}

type Reaction struct {
	Username    string `json:"Username"`
	Emoji       string `json:"Emoji"`
	Reaction_Id int64  `json:"Reaction_Id"`
}

type Chat struct {
	Chat_Id    int64     `json:"Chat_Id"`
	Chat_Type  string    `json:"Chat_Type"`
	Chat_Name  string    `json:"Chat_Name"`
	Group_Icon string    `json:"Group_Icon"`
	Created_At string    `json:"Created_At"`
	Members    []int64   `json:"Members"` // Assuming User struct is defined elsewhere and exported
	Messages   []Message `json:"Messages"`
}
type Chats []Chat

var chatMessage = []Message{
	Message{Message_Id: 101, Chat_Id: 1, Sender: "alice", Content: "Hello, Bob!", Content_Type: "text", Sent_At: "2023-10-01T10:05:00Z", Status: "sent", Reactions: []Reaction{{Username: "alice", Emoji: "👍"}, {Username: "alice", Emoji: "❤️"}}},
	Message{Message_Id: 102, Chat_Id: 1, Sender: "bob", Content: "Hi, Alice! How are you?", Content_Type: "text", Sent_At: "2023-10-01T10:06:00Z", Status: "delivered", Reactions: []Reaction{{Username: "bob", Emoji: "😊"}}},
	Message{Message_Id: 201, Chat_Id: 2, Sender: "charlie", Content: "Hey everyone, welcome to the group!", Content_Type: "text", Sent_At: "2023-11-15T15:35:00Z", Status: "sent", Reactions: []Reaction{{Username: "charlie", Emoji: "🎉"}}}}

var chats = Chats{
	Chat{Chat_Id: 1, Chat_Type: "private", Chat_Name: "alice", Group_Icon: "", Created_At: "2023-10-01T10:00:00Z", Members: []int64{1, 2}, Messages: []Message{chatMessage[0], chatMessage[1]}},
	Chat{Chat_Id: 2, Chat_Type: "group", Chat_Name: "friends", Group_Icon: "icon_url", Created_At: "2023-11-15T15:30:00Z", Members: []int64{3, 4, 5}, Messages: []Message{chatMessage[2]}},
}

func (rt *_router) startNewChat(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	var reqNewChat struct {
		User_Id int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqNewChat); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"}); encErr != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}
	_, ok := getUserByID(reqNewChat.User_Id)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "User not found"}); encErr != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	user, _ := currentUser(r)

	//------------------------------------ database error
	newChat := Chat{
		Chat_Id:    int64(len(chats)),
		Chat_Type:  "private",
		Chat_Name:  "",
		Group_Icon: "",
		Created_At: "timestamp",
		Members:    []int64{user.User_Id, reqNewChat.User_Id},
		Messages:   []Message{},
	}
	chats = append(chats, newChat)
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(newChat); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	user, ok := currentUser(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "Invalid user"}); encErr != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}
	// --------- database implamantation
	ChatsForUser := Chats{}
	for _, chat := range chats {
		for _, member := range chat.Members {
			if member == user.User_Id {
				ChatsForUser = append(ChatsForUser, chat)
				break
			}
		}
	}
	//-----------

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(ChatsForUser); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	chatID, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if encErr := json.NewEncoder(w).Encode(map[string]string{"error": "Invalid chat ID"}); encErr != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	//-------------- database implementation
	for _, chat := range chats {
		if chat.Chat_Id == chatID {
			w.WriteHeader(http.StatusOK)
			if encErr := json.NewEncoder(w).Encode(chat); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Chat not found", http.StatusNotFound)
}

type reqNewMessage struct {
	Content      string `json:"content"`
	Content_Type string `json:"content_type"`
	Sent_At      string `json:"sent_at"`
}

func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	var newMessage reqNewMessage
	if err := json.NewDecoder(r.Body).Decode(&newMessage); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	} else if len(newMessage.Content) < 1 || len(newMessage.Content) > 1000 {
		http.Error(w, "Message content length is invalid", http.StatusBadRequest)
		return
	}
	if newMessage.Content_Type != "text" && newMessage.Content_Type != "image" {
		http.Error(w, "Unsupported content type", http.StatusBadRequest)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Invalid user", http.StatusUnauthorized)
		return
	}

	//------------- database implementation
	for i, chat := range chats {
		if chat.Chat_Id == chatId {
			newMsg := Message{
				Message_Id:   int64(len(chat.Messages)),
				Chat_Id:      chatId,
				Sender:       user.Username,
				Content:      newMessage.Content,
				Content_Type: newMessage.Content_Type,
				Sent_At:      newMessage.Sent_At,
				Status:       "sent",
				Reactions:    []Reaction{},
			}
			chats[i].Messages = append(chats[i].Messages, newMsg)
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusCreated)
			if encErr := json.NewEncoder(w).Encode(newMsg); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Chat not found", http.StatusNotFound)
}

func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	messageId, err := strconv.ParseInt(ps.ByName("messageId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Invalid user", http.StatusUnauthorized)
		return
	}

	for i, chat := range chats {
		if chat.Chat_Id == chatId {
			for j, msg := range chat.Messages {
				if msg.Message_Id == messageId {
					if msg.Sender != user.Username {
						http.Error(w, "Forbidden: You can only delete your own messages", http.StatusForbidden)
						return
					}
					if chats[i].Messages[j].Content == "[deleted]" {
						return
					}
					// Delete the message
					chats[i].Messages[j].Content = "[deleted]"
					chats[i].Messages[j].Content_Type = "text"
					w.Header().Set("content-type", "application/json")
					w.WriteHeader(http.StatusOK)

					if encErr := json.NewEncoder(w).Encode(chat); encErr != nil {
						http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					}
					return
				}
			}
			http.Error(w, "Message not found", http.StatusNotFound)
			return
		}
	}
	http.Error(w, "Chat not found", http.StatusNotFound)
}

func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	messageId, err := strconv.ParseInt(ps.ByName("messageId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}
	var messageToForward *Message
	for _, chat := range chats {
		if chat.Chat_Id == chatId {
			for _, msg := range chat.Messages {
				if msg.Message_Id == messageId {
					messageToForward = &msg
					break
				}
			}
			break
		}
	}
	if messageToForward == nil {
		http.Error(w, "Message not found", http.StatusNotFound)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Invalid user", http.StatusUnauthorized)
		return
	}
	for i, chat := range chats {
		if chat.Chat_Id == chatId {
			newMsg := Message{
				Message_Id:   int64(len(chats[i].Messages)),
				Chat_Id:      chatId,
				Sender:       user.Username,
				Content:      messageToForward.Content,
				Content_Type: messageToForward.Content_Type,
				Sent_At:      "timestamp",
				Status:       "sent",
				Reactions:    []Reaction{},
			}
			chats[i].Messages = append(chats[i].Messages, newMsg)
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusCreated)
			if encErr := json.NewEncoder(w).Encode(newMsg); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Chat not found", http.StatusNotFound)
}

func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	messageId, err := strconv.ParseInt(ps.ByName("messageId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}

	var commentReq struct {
		Emoji string `json:"emoji"`
	}
	if err := json.NewDecoder(r.Body).Decode(&commentReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if len(commentReq.Emoji) < 1 || len(commentReq.Emoji) > 6 {
		http.Error(w, "Invalid character length", http.StatusBadRequest)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Invalid user", http.StatusUnauthorized)
		return
	}
	for i, chat := range chats {
		if chat.Chat_Id == chatId {
			for j, msg := range chat.Messages {
				if msg.Message_Id == messageId {
					newReaction := Reaction{
						Username:    user.Username,
						Emoji:       commentReq.Emoji,
						Reaction_Id: int64(len(msg.Reactions)),
					}
					chats[i].Messages[j].Reactions = append(chats[i].Messages[j].Reactions, newReaction)
					w.Header().Set("content-type", "application/json")
					w.WriteHeader(http.StatusCreated)
					if encErr := json.NewEncoder(w).Encode(chat); encErr != nil {
						http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					}
					return
				}
			}
			http.Error(w, "Message not found", http.StatusNotFound)
			return
		}
	}
	http.Error(w, "Chat not found", http.StatusNotFound)
}
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	messageId, err := strconv.Atoi(ps.ByName("messageId"))
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}
	reactionId, err := strconv.Atoi(ps.ByName("reactionId"))
	if err != nil {
		http.Error(w, "Invalid reaction ID", http.StatusBadRequest)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Invalid user", http.StatusUnauthorized)
		return
	}
	if chats[chatId].Messages[messageId].Reactions[reactionId].Username == user.Username {
		chats[chatId].Messages[messageId].Reactions[reactionId] = Reaction{}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		if encErr := json.NewEncoder(w).Encode(map[string]string{"status": "reaction deleted"}); encErr != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
	http.Error(w, "Reaction not found", http.StatusNotFound)
}

func (rt *_router) messageRead(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	messageId, err := strconv.ParseInt(ps.ByName("messageId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}
	// database implementation
	chats[chatId].Messages[messageId].Status = "read"
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(map[string]string{"status": "message marked as read"}); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}

func (rt *_router) searchUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	// Authentication check
	if !checkAuth(w, r) {
		return
	}

	queryValues := r.URL.Query()
	searchQuery := strings.ToLower(queryValues.Get("query"))
	if len(searchQuery) < 1 || len(searchQuery) > 40 {
		// w.WriteHeader(http.StatusBadRequest)

		http.Error(w, "username query parameter is required", http.StatusBadRequest)
		return
	}
	var matchedUsers []User
	for _, user := range Users {
		if strings.HasPrefix(strings.ToLower(user.Username), searchQuery) {
			matchedUsers = append(matchedUsers, user)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(matchedUsers); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}
