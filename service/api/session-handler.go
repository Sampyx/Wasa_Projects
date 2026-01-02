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
type registerRequest struct {
	Username string `json:"username"`
	Photo_url string `json:"photo_url"`
}
type loginResponse struct {
    Token string  `json:"token"`
    User  User `json:"user"`
}

var Users = []User{
 	{User_Id: 0, Username: "Maria", Photo_url: "http://example.com/maria.jpg"},
    {User_Id: 1, Username: "Mario", Photo_url: "http://example.com/mario.jpg"},
    {User_Id: 2, Username: "Markus", Photo_url: "http://example.com/mark.jpg"},
    {User_Id: 3, Username: "Luigi", Photo_url: "http://example.com/luigi.jpg"},
}

func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	var loginReq loginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]+$`, loginReq.Username)
	if !matched || len(loginReq.Username) < 3 || len(loginReq.Username) > 40 {
		http.Error(w, http.StatusBadRequest, `{"error": "Invalid username format"}`)
		return
	}

	for _, user := range Users {
		if user.Username == loginReq.Username { //strings.EqualFold(u.Username, req.Username)
			resp:= loginResponse{
				Token: strconv.Itoa(user.User_Id),
				User: user,
		}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
			return
		}
	}
	writeError(w, http.StatusUnauthorized, "User not found")
	if matchedUser == nil {}
	// If no existing user is found, create a new one

	
}