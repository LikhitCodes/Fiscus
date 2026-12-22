package database

import (
	"os"
	"testing"
	"time"

	"context"
)

func TestConnectDB(t *testing.T) {

	databaseUrl := os.Getenv("DATABASE_URL")

	if databaseUrl == "" {
		t.Skip("DATABASE_URL not set; skipping database integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := ConnectDB(ctx, databaseUrl)
	if err != nil {
		t.Fatalf("Cannot connect %v", err)
	}
	defer pool.Close()

	var result int
	err = pool.QueryRow(ctx, "select 1").Scan(&result)
	if err != nil {
		t.Fatalf("database query failed: %v", err)
	}

	if result != 1 {
		t.Errorf("expected 1, got %d", result)
	}

}
