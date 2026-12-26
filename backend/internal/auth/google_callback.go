package auth

import (
	"crypto/subtle"
	"encoding/json"
	"time"

	//"fmt"
	"net/http"

	"fiscus/backend/internal/database"
)

func clearOAuthCookies(w http.ResponseWriter) {
    for _, name := range []string{"oauth_state"} {
        http.SetCookie(w, &http.Cookie{
            Name:     name,
            Value:    "",
            Path:     "/",
            HttpOnly: true,
            MaxAge:   -1,
        })
    }
}

func (g *GoogleAuth) GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {

    // 1. Check whether Google returned an error.
    if r.URL.Query().Get("error") != "" {
        http.Error(w, "Google authentication failed", http.StatusUnauthorized)
        return
    }

    // 2. Retrieve state returned by Google.
    returnedState := r.URL.Query().Get("state")

    // 3. Retrieve the original state from our cookie.
    stateCookie, err := r.Cookie("oauth_state")
    if err != nil {
        http.Error(w, "Missing OAuth state", http.StatusBadRequest)
        return
    }

    // 4. Compare both state values.
    if subtle.ConstantTimeCompare(
        []byte(returnedState),
        []byte(stateCookie.Value),
    ) != 1 {
        clearOAuthCookies(w)
        http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
        return
    }

    clearOAuthCookies(w)

    // 5. Retrieve authorization code.
    code := r.URL.Query().Get("code")
    if code == "" {
        http.Error(w, "Missing authorization code", http.StatusBadRequest)
        return
    }

    // 6. Exchange authorization code for tokens.
    token, err := g.Config.Exchange(
        r.Context(),
        code,
    )
    if err != nil {
        http.Error(w, "Failed to exchange authorization code", http.StatusUnauthorized)
        return
    }

    // 7. Extract ID token.
    rawIDToken, ok := token.Extra("id_token").(string)
    if !ok || rawIDToken == "" {
        http.Error(w, "Missing ID token", http.StatusUnauthorized)
        return
    }

    // 8. Verify ID token.
    idToken, err := g.Verifier.Verify(r.Context(), rawIDToken)
    if err != nil {
        http.Error(w, "Invalid Google ID token", http.StatusUnauthorized)
        return
    }

    // 9. Extract user claims.
    var claims struct {
        Subject       string `json:"sub"`
        Email         string `json:"email"`
        EmailVerified bool   `json:"email_verified"`
        Name          string `json:"name"`
    }

    if err := idToken.Claims(&claims); err != nil {
        http.Error(w, "Could not read Google user information", http.StatusInternalServerError)
        return
    }

    // 10. Basic validation.
    if claims.Subject == "" || claims.Email == "" || !claims.EmailVerified {
        http.Error(w, "Invalid Google account information", http.StatusUnauthorized)
        return
    }

    //Now check whether the user exists inside our DB 
    userId,flag,userErr := database.FindGoogleUser(r.Context(),g.DB,claims.Subject)
    if userErr != nil {
        http.Error(w, "Unable to look up Fiscus account", http.StatusInternalServerError)
        return
    }
    //Create a user account if this google account is new
    if flag==false && userErr==nil{
        userId,userErr = database.CreateGoogleUser(r.Context(),g.DB,claims.Email,claims.Name,claims.Subject)
        if userErr!=nil{
            http.Error(w,"Unable to create account",http.StatusInternalServerError)
            return
        }
    }

    //create session for the user
    sessionToken,expiresAt,sessionErr := CreateSession(r.Context(),g.DB,userId)
    if sessionErr!=nil{
        http.Error(w,"Unable to create session",http.StatusInternalServerError)
        return
    }

    //set session cookie
    http.SetCookie(w, &http.Cookie{
        Name: "session_cookie",
        Value: sessionToken,
        Path: "/",
        HttpOnly: true,
        Secure: false,
        SameSite: http.SameSiteLaxMode,
        Expires: expiresAt,
        MaxAge: int(time.Until(expiresAt).Seconds()),
    })


    // Temporary: display what Google authenticated.
    w.Header().Set("Content-Type", "application/json")

    _ = json.NewEncoder(w).Encode(map[string]any{
        "user_id": userId,
        "email":   claims.Email,
        "name":    claims.Name,
    })
}