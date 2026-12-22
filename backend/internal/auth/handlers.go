package auth

import (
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