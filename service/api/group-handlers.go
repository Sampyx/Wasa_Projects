package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

func (rt *_router) createGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	var reqNewGroup struct {
		Name       string  `json:"name"`
		Members    []int64 `json:"members"`
		Group_Icon string  `json:"group_icon"`
	}

	err := json.NewDecoder(r.Body).Decode(&reqNewGroup)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	groupid, err := rt.db.CreateGroup(reqNewGroup.Name, reqNewGroup.Group_Icon, reqNewGroup.Members)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if encErr := json.NewEncoder(w).Encode(groupid); encErr != nil {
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
		User_Id int64 `json:"user_id"`
	}
	erre := json.NewDecoder(r.Body).Decode(&reqAddMember)
	if erre != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := rt.db.AddToGroup(int64(groupId), reqAddMember.User_Id); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(groupId); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	queryValues := r.URL.Query()
	groupId, err := strconv.Atoi(queryValues.Get("chat_id"))

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userIdStr := queryValues.Get("user_id")
	var userid int
	if userIdStr != "" {

		userid, err = strconv.Atoi(userIdStr)
	} else {

		userid, err = strconv.Atoi(r.Header.Get("Authorization"))
	}

	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	if err := rt.db.RemoveGroupMember(int64(groupId), int64(userid)); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (rt *_router) getGroupMembers(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	groupId, err := strconv.Atoi(r.URL.Query().Get("chat_id"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	members, err := rt.db.GetGroupMembers(int64(groupId))
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encErr := json.NewEncoder(w).Encode(members); encErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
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

	groupId, err := strconv.Atoi(r.URL.Query().Get("chat_id"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}
	if err := rt.db.UpdateGroupIcon(int64(groupId), reqSetGroupPhoto.Group_Icon); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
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

	// database implementation
	queryValues := r.URL.Query()
	groupId, err := strconv.Atoi(queryValues.Get("chat_id"))
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}
	if err := rt.db.UpdateGroupName(int64(groupId), reqSetGroupName.Group_Name); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
