package auth

import (
	"context"
	"errors"
	"fiscus/backend/internal/database"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type contextKey string

const userIdKey contextKey = "userID"

func (g *GoogleAuth) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_cookie")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		//fmt.Printf("Cookie value is %s",cookie.Value)
		sessionHash := HashSessionToken(cookie.Value)

		userId, err := database.FindSessionUser(r.Context(), g.DB, sessionHash)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		} else if err != nil {
			http.Error(w, "Database Query Failure", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), userIdKey, userId)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

//get userId from the context
func UserIDFromContext(ctx context.Context)(int64,bool){
	userID,ok := ctx.Value(userIdKey).(int64)
	return userID,ok
}

