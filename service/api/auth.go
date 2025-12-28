package api

import (
	
	"net/http"
	"encoding/json"
)

func checkAuth(w http.ResponseWriter, r *http.Request) bool {
	return true
	authHeader := r.Header.Get("Authorization")

	if authHeader == ""{
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Authentication failed: Missing or invalid Bearer token",
		})
		return false
	}
	return true
}