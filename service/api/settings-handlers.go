package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type setUsernameRequest struct {
	Username string `json:"username"`
}

type setPictureRequest struct {
	Photo_url string `json:"photo_url"`
}

func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	if !checkAuth(w, r) {
		return
	}

	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var picReq setPictureRequest
	if err := json.NewDecoder(r.Body).Decode(&picReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if len(picReq.Photo_url) < 10 || len(picReq.Photo_url) > 5*1024*1024 {
		http.Error(w, `{"error": "Invalid photo URL length"}`, http.StatusBadRequest)
		return
	}

	err = rt.db.SetMyPhoto(int64(userId), picReq.Photo_url)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "Photo updated successfully"}); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	userId, err := strconv.Atoi(r.Header.Get("Authorization"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	var newUsername setUsernameRequest
	if err := json.NewDecoder(r.Body).Decode(&newUsername); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]+$`, newUsername.Username)

	if !matched || len(newUsername.Username) < 3 || len(newUsername.Username) > 40 {
		http.Error(w, `{"error": "Invalid username format"}`, http.StatusBadRequest)
		return
	}

	err = rt.db.SetMyUserName(int64(userId), newUsername.Username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
