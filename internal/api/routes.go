package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

func SetupRouter(handler *Handler) *mux.Router {
	router := mux.NewRouter()

	// API路由
	apiRouter := router.PathPrefix("/api/v1").Subrouter()
	apiRouter.HandleFunc("/upload", handler.UploadHandler).Methods("POST")
	apiRouter.HandleFunc("/ask", handler.AskHandler).Methods("POST")
	apiRouter.HandleFunc("/chat", handler.ChatHandler).Methods("POST")
	apiRouter.HandleFunc("/conversations", handler.GetConversationsHandler).Methods("GET")
	apiRouter.HandleFunc("/chat/history", handler.GetConversationHistoryHandler).Methods("GET")

	// 静态文件服务
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/static")))

	return router
}
