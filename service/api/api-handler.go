package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	rt.router.GET("/", rt.getHelloWorld)
	rt.router.GET("/context", rt.wrap(rt.getContextReply))
	rt.router.POST("/login", rt.doLogin) // OK

	// Profile routes
	rt.router.GET("/search/users", rt.searchUsers) // OK

	rt.router.PATCH("/settings/username", rt.setMyUserName) // OK
	rt.router.PATCH("/settings/photo", rt.setMyPhoto)       // OK
	// Chat routes
	rt.router.GET("/chats", rt.getMyConversations)               // OK
	rt.router.GET("/chats/:chatId/messages", rt.getConversation) // OK
	rt.router.POST("/chats/:chatId/messages", rt.sendMessage)    // OK
	rt.router.DELETE("/chats/:chatId/messages/:messageId", rt.deleteMessage)
	rt.router.POST("/chats/:chatId/messages/:messageId/forward", rt.forwardMessage)
	rt.router.DELETE("/chats/:chatId/messages/:messageId/reactions", rt.uncommentMessage) // OK
	rt.router.POST("/chats/:chatId/messages/:messageId/reactions", rt.commentMessage)     // OK
	rt.router.POST("/chats", rt.startNewChat)                                             // OK
	rt.router.PATCH("/chats/:chatId/messages/read", rt.messageRead)                       // OK
	// Group routes
	rt.router.POST("/groups", rt.createGroup)
	rt.router.PUT("/groups/:groupId/members", rt.addToGroup)      // OK
	rt.router.DELETE("/groups/:groupId/members", rt.leaveGroup)   // OK
	rt.router.GET("/groups/:groupId/members", rt.getGroupMembers) // OK
	rt.router.PUT("/groups/:groupId/name", rt.setGroupName)       // OK
	rt.router.PUT("/groups/:groupId/photo", rt.setGroupPhoto)     // OK

	// Special routes
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
