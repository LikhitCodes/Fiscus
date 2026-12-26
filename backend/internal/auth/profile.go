package auth

import (
	"encoding/json"
	"net/http"
)

func (g *GoogleAuth) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	userId, found := UserIDFromContext(r.Context())
	if !found {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(map[string]any{
		"user_id": userId,
	})
}
