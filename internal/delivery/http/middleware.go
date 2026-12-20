package http

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/service"
)

type contextKey string

const userLoginKey contextKey = "user_login"

func authMiddleware(authService *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.URL.Query().Get("token")
			if token == "" {
				token = r.Header.Get("Authorization")

				if len(token) > 7 && token[:7] == "Bearer " {
					token = token[7:]
				}
			}
			if token == "" {
				writeError(w, domain.NewUnauthorized("token required"))
				return
			}
			login, err := authService.ValidateToken(r.Context(), token)
			if err != nil {
				writeError(w, err)
				return
			}
			ctx := context.WithValue(r.Context(), userLoginKey, login)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr)
		next.ServeHTTP(w, r)
		slog.Info("response",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start).String())
	})
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "error", rec)
				writeError(w, domain.NewInternal(nil))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func getUserLogin(ctx context.Context) string {
	if login, ok := ctx.Value(userLoginKey).(string); ok {
		return login
	}
	return ""
}
