package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

func (rt *_router) startNewChat(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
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

	chat, err := rt.db.StartNewChat(int64(userId), reqNewChat.User_Id)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(chat); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	Chats, err := rt.db.GetMyConversations(int64(userId))
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(Chats); encErr != nil {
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

	messages, err := rt.db.GetConversation(chatID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(messages); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

type reqNewMessage struct {
	Content             string `json:"content"`
	Content_Type        string `json:"content_type"`
	File_Content        string `json:"file_content"`
	Reply_To_Message_Id *int64 `json:"reply_to_message_id,omitempty"`
}

func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	// ... code continues -> wait, I cannot use replace like this if I don't give 3-5 lines context
	// Ah, I need to see the file to replace properly. I will read it first.

	chatId, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	var newMessage reqNewMessage
	if err := json.NewDecoder(r.Body).Decode(&newMessage); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	// Validate content length: text messages must be between 1 and 1000 chars.
	// Allow content to be empty if file_content is present
	if len(newMessage.Content) < 1 && len(newMessage.File_Content) < 1 {
		http.Error(w, "Message content length is invalid", http.StatusBadRequest)
		return
	}
	switch newMessage.Content_Type {
	case "text":
		if len(newMessage.Content) > 1000 {
			http.Error(w, "Message content length is invalid", http.StatusBadRequest)
			return
		}
	case "image":
		if len(newMessage.File_Content) > 5*1024*1024 {
			http.Error(w, "Image content too large", http.StatusRequestEntityTooLarge)
			return
		}
	default:
		http.Error(w, "Unsupported content type", http.StatusBadRequest)
		return
	}

	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	mssgId, err := rt.db.SendMessage(chatId, int64(userId), newMessage.Content, newMessage.File_Content, newMessage.Content_Type, false, newMessage.Reply_To_Message_Id)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(mssgId); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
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
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	if err := rt.db.DeleteMessage(messageId, chatId, int64(userId)); err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "User is not the sender") {
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": errMsg})
			return
		}
		if strings.Contains(strings.ToLower(errMsg), "not found") || strings.Contains(strings.ToLower(errMsg), "not deleted") {
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": errMsg})
			return
		}
		rt.baseLogger.WithError(err).Error("Delete message failed")
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Database error"})
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(map[string]string{"status": "message deleted"}); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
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
	var forwardReq struct {
		DestinationChatId int64 `json:"destination_chat_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&forwardReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	mssgid, err := rt.db.ForwardMessage(messageId, chatId, forwardReq.DestinationChatId, int64(userId))
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(mssgid); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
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
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	reactionId, err := rt.db.CommentMessage(messageId, int64(userId), commentReq.Emoji)
	if err != nil {

		http.Error(w, "Database error", http.StatusInternalServerError)

		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(reactionId); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	_, err := strconv.ParseInt(ps.ByName("chatId"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}
	messageId, err := strconv.Atoi(ps.ByName("messageId"))
	if err != nil {
		http.Error(w, "Invalid message ID", http.StatusBadRequest)
		return
	}
	reactionIdStr := r.URL.Query().Get("reactionId")
	reactionId, err := strconv.Atoi(reactionIdStr)

	if err != nil {
		http.Error(w, "Invalid reaction ID", http.StatusBadRequest)
		return
	}
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	err = rt.db.UncommentMessage(int64(messageId), int64(userId), int64(reactionId))
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNoContent)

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

	userId, err := strconv.ParseInt(r.Header.Get("Authorization"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	err = rt.db.MessageRead(chatId, userId)
	if err != nil {

		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNoContent)

}

func (rt *_router) searchUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	if !checkAuth(w, r) {
		return
	}

	queryValues := r.URL.Query()
	searchQuery := (queryValues.Get("query"))
	if len(searchQuery) < 1 || len(searchQuery) > 40 {

		http.Error(w, "username query parameter is required", http.StatusBadRequest)
		return
	}
	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	users, err := rt.db.SearchUsers(searchQuery, int64(userId))
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(users); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}
