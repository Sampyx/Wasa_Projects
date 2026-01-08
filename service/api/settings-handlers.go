package api

import (
	"encoding/json"
	"net/http"
	"regexp"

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

	me, ok := currentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var picReq setPictureRequest
	if err := json.NewDecoder(r.Body).Decode(&picReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if len(picReq.Photo_url) < 10 || len(picReq.Photo_url) > 2048 {
		http.Error(w, `{"error": "Invalid photo URL length"}`, http.StatusBadRequest)
		return
	}

	for i := range Users {
		if Users[i].User_Id == me.User_Id {
			Users[i].Photo_url = picReq.Photo_url
			if err := json.NewEncoder(w).Encode(Users[i]); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "User not found", http.StatusNotFound)
}
func (rt *_router) setMyUsername(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}

	me, ok := currentUser(r)
	if !ok {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	var newUsername setUsernameRequest
	if err := json.NewDecoder(r.Body).Decode(&newUsername); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]+$`, newUsername.Username)
	for _, u := range Users {
		if u.Username == newUsername.Username {
			http.Error(w, `{"error": "Username already taken"}`, http.StatusConflict)
			return
		}
	}
	if !matched || len(newUsername.Username) < 3 || len(newUsername.Username) > 40 {
		http.Error(w, `{"error": "Invalid username format"}`, http.StatusBadRequest)
		return
	}

	for i := range Users {
		if Users[i].User_Id == me.User_Id {
			Users[i].Username = newUsername.Username
			if err := json.NewEncoder(w).Encode(Users[i]); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "User not found", http.StatusNotFound)

}
