package api

import (
	"encoding/json"
	"github.com/julienschmidt/httprouter"
	"net/http"
	"strings"
)

//getSearchUsers returns the list of users that match the search query


func (rt *_router) getSearchUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	// authentication check can be added here the 403 error
	if !checkAuth(w,r) {
		return
	}

	queryValues := r.URL.Query()
	searchQuery := strings.ToLower(queryValues.Get("username"))
	if len(searchQuery) < 1 {
	searchQuery := strings.ToLower(queryValues.Get("query"))
	if len(searchQuery) < 1 || len(searchQuery) > 40 {
		// w.WriteHeader(http.StatusBadRequest)

		http.Error(w, "username query parameter is required", http.StatusBadRequest)
		return
	}
	var matchedUsers []User
	for _, user := range Users {
		if strings.HasPrefix(strings.ToLower(user.Username), searchQuery) {
			matchedUsers = append(matchedUsers, user)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(matchedUsers)
}
