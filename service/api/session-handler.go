package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
	"github.com/julienschmidt/httprouter"
)

type loginRequest struct {
	Username  string `json:"username"`
	Photo_url string `json:"photo_url"`
}
type loginResponse struct {
	Token string            `json:"token"`
	User  struct_types.User `json:"user"`
}

func checkAuth(w http.ResponseWriter, r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		http.Error(w, "Missing or invalid Bearer token", http.StatusUnauthorized)
		return false
	}
	return true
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
	user, messg, err := rt.db.DoLogin(loginReq.Username, loginReq.Photo_url)
	if err != nil {
		http.Error(w, messg, http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, `{"error": "Login failed"}`, http.StatusUnauthorized)
		return
	}

	resp := loginResponse{
		Token: strconv.Itoa(int(user.User_Id)),
		User:  *user,
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}
