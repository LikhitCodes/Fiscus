package auth

import (
	"fiscus/backend/internal/database"
	"net/http"
	"time"
)

func (g *GoogleAuth) GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {

	state, err := GenerateState()
	if err != nil {
		http.Error(w, "Could not initiate login", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
		Expires:  time.Now().Add(5 * time.Minute),
	})

	url := g.Config.AuthCodeURL(state)

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (g *GoogleAuth) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_cookie")
	if err == nil && cookie.Value != "" {
		cookieHash := HashSessionToken(cookie.Value)
		err = database.RevokeSession(r.Context(), g.DB, cookieHash)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_cookie",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}
