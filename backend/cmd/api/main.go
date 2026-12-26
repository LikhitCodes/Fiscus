package main

import (
	"context"
	"fiscus/backend/internal/auth"
	"fiscus/backend/internal/database"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Could not load env")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.ConnectDB(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Could not connect to DB %v", err)
	}

	fmt.Println("Database sucessfully connected")

	defer pool.Close()

	googleAuth, err := auth.NewGoogleAuth(
		ctx,
		os.Getenv("GOOGLE_CLIENT_ID"),
		os.Getenv("GOOGLE_CLIENT_SECRET"),
		os.Getenv("GOOGLE_REDIRECT_URL"),
		pool,
	)

	if err != nil {
		log.Fatalf("Failed to initialize Google authentication: %v", err)
	}

	http.HandleFunc(
		"GET /auth/google/login",
		googleAuth.GoogleLoginHandler,
	)

	http.HandleFunc(
		"GET /auth/google/callback",
		googleAuth.GoogleCallbackHandler,
	)

	http.HandleFunc(
		"GET /auth/logout",
		googleAuth.LogoutHandler,
	)

	http.Handle(
		"/api/profile",
		googleAuth.AuthMiddleware(http.HandlerFunc(googleAuth.ProfileHandler)),
	)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
