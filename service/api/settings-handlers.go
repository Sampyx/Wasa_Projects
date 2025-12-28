package api

import (
	"encoding/json"
	"github.com/julienschmidt/httprouter"
	"net/http"
	"regexp"
	"strconv"
)
func (rt *_router) setProfilePicture(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

}
func (rt *_router) setUsername(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	w.Header().Set("content-type", "application/json")

	id, err := strconv.Atoi(ps.ByName("User_Id"))
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if id < 0 || id >= len(Users) {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var user User
	for _, u := range Users {
		if u.User_Id == id {
			user = u
			break
		}
	}
	
	newUsername := r.URL.Query().Get("username")
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._]+$`, newUsername)

	if !matched || len(newUsername) < 3 || len(newUsername) > 40 {
		http.Error(w, `{"error": "Invalid username length"}`, http.StatusBadRequest)
		return
	}
	user.Username = newUsername

	json.NewEncoder(w).Encode(user)
}