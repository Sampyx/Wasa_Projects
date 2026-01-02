package api

import (
	"encoding/json"
	"github.com/julienschmidt/httprouter"
	"net/http"
)

type Message struct {
    Message_Id   int64    `json:"Message_Id"`
    Chat_Id      int64    `json:"Chat_Id"`
    Sender       string   `json:"Sender"`
    Content      string   `json:"Content"`
    Content_Type string   `json:"Content_Type"`
    Sent_At      string   `json:"Sent_At"`
    Status       string   `json:"Status"`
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
    Members    []User    `json:"Members"` // Assuming User struct is defined elsewhere and exported
    Messages   []Message `json:"Messages"`
}
type Chats []Chat


var chatMessage = []Message{
	Message{Message_Id: 101, Chat_Id: 1, Sender: "alice", Content: "Hello, Bob!", Content_Type: "text", Sent_At: "2023-10-01T10:05:00Z", Status: "sent", Reactions: []Reaction{{Username: "alice", Emoji: "👍"}, {Username: "alice", Emoji: "❤️"}}},
	Message{Message_Id: 102, Chat_Id: 1, Sender: "bob", Content: "Hi, Alice! How are you?", Content_Type: "text", Sent_At: "2023-10-01T10:06:00Z", Status: "delivered", Reactions: []Reaction{{Username: "bob", Emoji: "😊"}}},
	Message{Message_Id: 201, Chat_Id: 2, Sender: "charlie", Content: "Hey everyone, welcome to the group!", Content_Type: "text", Sent_At: "2023-11-15T15:35:00Z", Status: "sent", Reactions: []Reaction{{Username: "charlie", Emoji: "🎉"}}}}

var chats = Chats{
	Chat{Chat_Id: 1, Chat_Type: "private", Chat_Name: "alice", Group_Icon: "", Created_At: "2023-10-01T10:00:00Z", Members: []User{{User_Id: 0, Username: "alice"}, {User_Id: 1, Username: "bob"}}, Messages: []Message{chatMessage[0], chatMessage[1]}},
	Chat{Chat_Id: 2, Chat_Type: "group", Chat_Name: "friends", Group_Icon: "icon_url", Created_At: "2023-11-15T15:30:00Z", Members: []User{{User_Id: 2, Username: "charlie"}, {User_Id: 3, Username: "david"}, {User_Id: 4, Username: "eve"}}, Messages: []Message{chatMessage[2]}},
}

func (rt *_router) getMyChats(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w,r) {
		return
	}

    ChatsForUser := Chats{}
    for _, chat := range Chats {
        for _, member := range chat.Members {
            if member.User_Id == currentUser(r).User_Id {
                ChatsForUser = append(ChatsForUser, chat)
                break
            }
    }
	
	w.Header().Set("content-type", "application/json")
    w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ChatsForUser)
    }   
}
