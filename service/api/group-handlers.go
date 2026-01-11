package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) createGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	var reqNewGroup struct {
		Name       string  `json:"Name"`
		Members    []int64 `json:"Members"`
		Group_Icon string  `json:"Group_Icon"`
	}

	err := json.NewDecoder(r.Body).Decode(&reqNewGroup)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	newGroup := struct_types.Chat{
		Chat_Id:    int64(len(chats)),
		Chat_Type:  "group",
		Chat_Name:  reqNewGroup.Name,
		Group_Icon: reqNewGroup.Group_Icon,
		Members:    reqNewGroup.Members,
		Created_At: "timestamp",
		Messages:   []struct_types.Message{},
	}
	chats = append(chats, newGroup)

	// Implementation for creating a group goes here
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(newGroup); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	queryValues := r.URL.Query()
	groupId, err := strconv.Atoi(queryValues.Get("chat_id"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	var reqAddMember struct {
		user_id int64 // `json:"user_id"`
	}
	erre := json.NewDecoder(r.Body).Decode(&reqAddMember)
	if erre != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if reqAddMember.user_id < 0 || reqAddMember.user_id >= int64(len(Users)) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	for _, member := range chats[groupId].Members {
		if member == reqAddMember.user_id {
			http.Error(w, "User already in group", http.StatusBadRequest)
			return
		} else if user, _ := currentUser(r); user.User_Id == member {
			chats[groupId].Members = append(chats[groupId].Members, reqAddMember.user_id)
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"status": "member added"}); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Only group members can add new members", http.StatusForbidden)
}

func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	var reqLeaveGroup struct {
		User_Id int64 `json:"user_id"`
	}
	err := json.NewDecoder(r.Body).Decode(&reqLeaveGroup)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	queryValues := r.URL.Query()
	groupId, err := strconv.Atoi(queryValues.Get("chat_id"))

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	for _, member := range chats[groupId].Members {
		if member == reqLeaveGroup.User_Id {
			// Remove user from group members
			var updatedMembers []int64
			for _, m := range chats[groupId].Members {
				if m != reqLeaveGroup.User_Id {
					updatedMembers = append(updatedMembers, m)
				}
			}
			chats[groupId].Members = updatedMembers
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			if encErr := json.NewEncoder(w).Encode(map[string]string{"status": "left group"}); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "User is not a member of the group", http.StatusBadRequest)

}
func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	var reqSetGroupPhoto struct {
		Group_Icon string `json:"group_icon"`
	}
	err := json.NewDecoder(r.Body).Decode(&reqSetGroupPhoto)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	groupId, err := strconv.Atoi(r.URL.Query().Get("chat_id"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}
	for _, member := range chats[groupId].Members {
		if member == user.User_Id {
			// User is a member of the group, proceed to set group photo
			chats[groupId].Group_Icon = reqSetGroupPhoto.Group_Icon
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			if encErr := json.NewEncoder(w).Encode(chats[groupId]); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Only group members can set group photo", http.StatusForbidden)
}

func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	var reqSetGroupName struct {
		Group_Name string `json:"group_name"`
	}
	err := json.NewDecoder(r.Body).Decode(&reqSetGroupName)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// database implementation
	queryValues := r.URL.Query()
	groupId, err := strconv.Atoi(queryValues.Get("chat_id"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}
	for _, member := range chats[groupId].Members {
		if member == user.User_Id {
			// User is a member of the group, proceed to set group photo
			chats[groupId].Chat_Name = reqSetGroupName.Group_Name
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			if encErr := json.NewEncoder(w).Encode(chats[groupId]); encErr != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Only group members can set group photo", http.StatusForbidden)
}
