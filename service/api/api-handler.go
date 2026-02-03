package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	rt.router.GET("/", rt.getHelloWorld)
	rt.router.GET("/context", rt.wrap(rt.getContextReply))
	rt.router.POST("/login", rt.doLogin)

	// Profile routes
	rt.router.GET("/search/users", rt.searchUsers)

	rt.router.PATCH("/settings/username", rt.setMyUserName)
	rt.router.PATCH("/settings/photo", rt.setMyPhoto)
	// Chat routes
	rt.router.GET("/chats", rt.getMyConversations)
	rt.router.GET("/chats/:chatId/messages", rt.getConversation)
	rt.router.POST("/chats/:chatId/messages", rt.sendMessage)
	rt.router.DELETE("/chats/:chatId/messages/:messageId", rt.deleteMessage)
	rt.router.POST("/chats/:chatId/messages/:messageId/forward", rt.forwardMessage)
	rt.router.DELETE("/chats/:chatId/messages/:messageId/reactions", rt.uncommentMessage)
	rt.router.POST("/chats/:chatId/messages/:messageId/reactions", rt.commentMessage)
	rt.router.POST("/chats", rt.startNewChat)
	rt.router.POST("/chats/:chatId/messages/:messageId/read", rt.messageRead)
	// Group routes
	rt.router.POST("/groups", rt.createGroup)
	rt.router.PUT("/groups/:groupId/members", rt.addToGroup)
	rt.router.DELETE("/groups/:groupId/members", rt.leaveGroup)
	rt.router.GET("/groups/:groupId/members", rt.getGroupMembers)
	rt.router.PUT("/groups/:groupId/name", rt.setGroupName)
	rt.router.PUT("/groups/:groupId/photo", rt.setGroupPhoto)

	// Special routes
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
