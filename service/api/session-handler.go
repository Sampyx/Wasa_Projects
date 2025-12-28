package api

import (
	"net/http"
	"encoding/json"
	"github.com/julienschmidt/httprouter"
	"regexp"
)
type User struct {
	User_Id   int		`json:"User_Id"`
	Username  string	`json:"Username"`
	Photo_url string	`json:"Photo_url"`
}
type loginRequest struct {
	Username string `json:"username"`
}


var Users = []User{
	{0, "Maria", "http://example.com/maria.jpg"},
	{1, "Mario", "http://example.com/mario.jpg"},
	{2, "Markus", "http://example.com/mark.jpg"},
	{3, "Luigi", "http://example.com/luigi.jpg"},
}

func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	var loginReq loginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]+$`, loginReq.Username)
	if !matched || len(loginReq.Username) < 3 || len(loginReq.Username) > 40 {
		http.Error(w, `{"error": "Invalid username format"}`, http.StatusBadRequest)
		return
	}

	var matchedUser *User
	for _, user := range Users {
		if user.Username == loginReq.Username { //strings.EqualFold(u.Username, req.Username)
			matchedUser = &user
			break
		}
	}

	if matchedUser == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(matchedUser)
}