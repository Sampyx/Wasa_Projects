package api

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (rt *_router) createGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	// Implementation for creating a group goes here
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
}
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	// Implementation for adding a user to a group goes here
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
}
func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	// Implementation for leaving a group goes here
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
}
func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	// Implementation for setting group picture goes here
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
}
func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if !checkAuth(w, r) {
		return
	}
	// Implementation for setting group name goes here
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
}
