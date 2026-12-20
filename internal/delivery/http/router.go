package http

import (
	"net/http"

	"github.com/DrummDaddy/document-server/internal/service"
)

func NewRouter(authService *service.AuthService, docService *service.DocumentService) http.Handler {
	handler := NewHandler(authService, docService)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", handler.Register)
	mux.HandleFunc("POST /api/auth", handler.Login)
	mux.HandleFunc("DELETE /api/auth", handler.Logout)

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("POST /api/docs", handler.CreateDocument)
	protectedMux.HandleFunc("GET /api/docs", handler.GetDocumentList)
	protectedMux.HandleFunc("HEAD /api/docs", handler.GetDocumentList)
	protectedMux.HandleFunc("GET /api/docs", handler.GetDocument)
	protectedMux.HandleFunc("HEAD /api/docs", handler.GetDocument)
	protectedMux.HandleFunc("DELETE /api/docs", handler.DeleteDocument)

	mux.Handle("/", authMiddleware(authService)(protectedMux))

	return loggingMiddleware(recoveryMiddleware(mux))
}
