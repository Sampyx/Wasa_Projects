package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type User struct {
	User_Id   int64  `json:"User_Id"`
	Username  string `json:"Username"`
	Photo_url string `json:"Photo_url"`
}

type loginRequest struct {
	Username  string `json:"username"`
	Photo_url string `json:"photo_url"`
}
type loginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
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
		http.Error(w, `{"error": "Invalid username format"}`, http.StatusBadRequest)
		return
	}

	for _, user := range Users {
		if user.Username == loginReq.Username { // strings.EqualFold(u.Username, req.Username)
			resp := loginResponse{
				Token: strconv.Itoa(int(user.User_Id)),
				User:  user,
			}
			if loginReq.Photo_url != "" {
				http.Error(w, `{"error": "Cannot register again"}`, http.StatusBadRequest)
				return
			}

			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			if err := json.NewEncoder(w).Encode(resp); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}
	}

	if loginReq.Photo_url == "" {
		loginReq.Photo_url = "http://example.com/default.jpg"
	}
	newUser := User{
		User_Id:   int64(len(Users)),
		Username:  loginReq.Username,
		Photo_url: loginReq.Photo_url,
	}
	Users = append(Users, newUser)
	resp := loginResponse{
		Token: strconv.Itoa(int(newUser.User_Id)),
		User:  newUser,
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}
