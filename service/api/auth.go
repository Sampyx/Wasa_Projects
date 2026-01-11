package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Sampyx/Wasa_Projects/service/struct_types"
)

func checkAuth(w http.ResponseWriter, r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		http.Error(w, "Missing or invalid Bearer token", http.StatusUnauthorized)
		return false
	}
	idStr := strings.TrimSpace(auth)
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
		return false
	}
	if _, ok := getUserByID(int64(userID)); !ok {
		http.Error(w, "Unknown user", http.StatusForbidden)
		return false
	}
	return true
}

func currentUser(r *http.Request) (struct_types.User, bool) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return struct_types.User{}, false
	}
	idStr := strings.TrimSpace(auth)
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		return struct_types.User{}, false
	}
	return getUserByID(int64(userID))
}

func getUserByID(id int64) (struct_types.User, bool) {
	for _, u := range Users {
		if u.User_Id == id {
			return u, true
		}
	}
	return struct_types.User{}, false
}
