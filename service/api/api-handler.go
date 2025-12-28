package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	rt.router.GET("/", rt.getHelloWorld)
	rt.router.GET("/context", rt.wrap(rt.getContextReply))
	rt.router.POST("/session", rt.doLogin)

	// Profile routes
	rt.router.GET("/search/users", rt.getSearchUsers)
	rt.router.GET("/chats", rt.getMyChats)
	rt.router.PATCH("/settings/username", rt.setUsername)
	rt.router.PATCH("/settings/profile-picture", rt.setProfilePicture)

	// Special routes
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
