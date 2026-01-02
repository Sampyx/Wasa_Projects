package api

import (
	
	"net/http"
	"encoding/json"
	"strconv"
	"strings"

)

func checkAuth(w http.ResponseWriter, r *http.Request) bool {
    auth := r.Header.Get("Authorization")
    if auth == "" {
        http.Error(w, "Missing or invalid Bearer token"	, http.StatusUnauthorized)
        return false
    }
    idStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer"))
    userID, err := strconv.Atoi(idStr)
    if err != nil {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
        return false
    }
    if _, ok := getUserByID(userID); !ok {
		http.Error(w, "Unknown user", http.StatusForbidden)
        return false
    }
    return true
}

func currentUser(r *http.Request) (User, bool) {
    auth := r.Header.Get("Authorization")
    if auth == ""  {
        return User{}, false
    }
    userID, err := strconv.Atoi(auth)
    if err != nil {
        return User{}, false
    }
    return getUserByID(userID)
}

func getUserByID(id int) (User, bool) {
    for _, u := range Users {
        if u.User_Id == id {
            return u, true
        }
    }
    return User{}, false
}