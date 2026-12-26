package database

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestFindGoogleUser(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := ConnectDB(ctx, databaseURL)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	InsertUserQuery := `insert into users(email,display_name)
						values($1,$2) returning id`

	InsertAuthIdentityQuery := `Insert into auth_identities(user_id,provider,provider_user_id)
								values($1,$2,$3) returning id`

	var generatedUserId int64
	var generatedUserIdInAuthTable string

	err1 := pool.QueryRow(ctx, InsertUserQuery, "temp@gmail.com", "tempTestUsr").Scan(&generatedUserId)
	if err1 != nil {
		t.Fatalf("User not Inserted : %v", err1)
	}
	t.Logf("A test user inserted with id : %d", generatedUserId)

	err2 := pool.QueryRow(ctx, InsertAuthIdentityQuery, generatedUserId, "google", "1009").Scan(&generatedUserIdInAuthTable)
	if err2 != nil {
		t.Fatalf("User not inserted in auth_identities table : %v", err2)
	}
	t.Logf("the test user has been added google login and has id : %s", generatedUserIdInAuthTable)

	t.Run("existing Google user", func(t *testing.T) {
		userID, found, err := FindGoogleUser(ctx, pool, "1009")

		if err != nil {
			t.Fatalf("FindGoogleUser returned an error: %v", err)
		}

		if !found {
			t.Fatal("Expected user to be found, but wasn't")
		}

		t.Logf("THe found user is : %d", userID)
	})

	t.Run("non-existing Google user", func(t *testing.T) {
		userID, found, err := FindGoogleUser(ctx, pool, "100")

		if err != nil {
			t.Fatalf("FindGoogleUser returned an error: %v", err)
		}

		if found {
			t.Fatalf("Expected user not to be found, but got user ID %d", userID)
		}

		if userID != 0 {
			t.Errorf("Expected user ID 0, got %d", userID)
		}
	})

	t.Cleanup(func() {

		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		DeleteUserInAuthTableQuery := `delete from auth_identities where id = $1`
		DeleteUserQuery := `delete from users where id = $1`

		cmdTag, err3 := pool.Exec(cleanupCtx, DeleteUserInAuthTableQuery, generatedUserIdInAuthTable)
		if err3 != nil {
			t.Fatalf("While deleting test user in auth table : %v", err3)
		}
		if cmdTag.RowsAffected() == 0 {
			t.Fatalf("No user found with id : %s", generatedUserIdInAuthTable)
		}

		cmdTag, err3 = pool.Exec(cleanupCtx, DeleteUserQuery, generatedUserId)
		if err3 != nil {
			t.Fatalf("While deleting test user in users table : %v", err3)
		}
		if cmdTag.RowsAffected() == 0 {
			t.Fatalf("No user found with id : %d", generatedUserId)
		}

		t.Logf("Both test users deleted")

		defer pool.Close()
	})
}
