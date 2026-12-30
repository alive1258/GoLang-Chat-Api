package middleware

import (
	"context"
	"net/http"
	"strings"

	"real-time-chat-api/internal/auth"
)

type ctxKey string

const userKey ctxKey = "user"

type AuthUser struct {
	UserID   int64
	Username string
}

func Auth(svc *auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok := r.URL.Query().Get("token")
			if tok == "" {
				h := r.Header.Get("Authorization")
				if strings.HasPrefix(h, "Bearer ") {
					tok = strings.TrimPrefix(h, "Bearer ")
				}
			}
			if tok == "" {
				http.Error(w, `{"success":false,"error":"missing token"}`, http.StatusUnauthorized)
				return
			}
			claims, err := svc.ParseToken(tok)
			if err != nil {
				http.Error(w, `{"success":false,"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), userKey, &AuthUser{
				UserID:   claims.UserID,
				Username: claims.Username,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) *AuthUser {
	u, _ := ctx.Value(userKey).(*AuthUser)
	return u
}