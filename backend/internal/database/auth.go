package database

import (
	"context"
	"errors"
	"fmt"
	"time"
	//"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	//"google.golang.org/grpc/credentials/google"
)

// Select the user from DB with the GoogleSub id from google login
func FindGoogleUser(ctx context.Context, pool *pgxpool.Pool, googleSub string) (int64, bool, error) {
	var usrId int64

	query := `select user_id 
				from auth_identities 
				where provider =  'google' and provider_user_id = $1`

	err := pool.QueryRow(ctx, query, googleSub).Scan(&usrId)
	if err != nil {
		//User Dosent exist, eventually calling CreateGoogleUser()
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, nil
		}
		//in case of actual query execution error
		return 0, false, fmt.Errorf("Finding Google User : %w", err)
	}
	return usrId, true, nil
}

// Create user if not present in system via google login
func CreateGoogleUser(ctx context.Context, pool *pgxpool.Pool, email string, name string, googleSub string) (int64, error) {
	var generatedUserId int64
	//Begin a transaction
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		//Create user
		insertUserQuery := `Insert into users(email,display_name)
							values($1,$2) returning id`
		insertErr := tx.QueryRow(ctx, insertUserQuery, email, name).Scan(&generatedUserId)
		if insertErr != nil {
			return fmt.Errorf("Error in creating user : %w", insertErr)
		}
		//Create google auth for the created user
		insertUserInAuthQuery := `Insert into auth_identities(user_id, provider, provider_user_id)
									values($1,$2,$3)`
		_, insertErr = tx.Exec(ctx, insertUserInAuthQuery, generatedUserId, "google", googleSub)
		if insertErr != nil {
			return fmt.Errorf("Error in creating google auth for user : %w", insertErr)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return generatedUserId, nil
}

// Store session hash in DB
func StoreSession(ctx context.Context, pool *pgxpool.Pool, userID int64, sessionHash string, expiresAt time.Time) error {
	insertHashQuery := `Insert into sessions(user_id,token_hash,expires_at)
						values($1,$2,$3)`
	_, err := pool.Exec(ctx, insertHashQuery, userID, sessionHash, expiresAt)
	if err != nil {
		return fmt.Errorf("Error in inserting session hash :%w", err)
	}
	return nil
}

// revoke session
func RevokeSession(ctx context.Context, pool *pgxpool.Pool, sessionHash string) error {
	revokeSessionQuery := `Update sessions set revoked_at=NOW() where token_hash=$1`
	_, err := pool.Exec(ctx, revokeSessionQuery, sessionHash)
	if err != nil {
		return fmt.Errorf("error in revoking the sesison: %w", err)
	}
	return nil
}

// find the user from current session
func FindSessionUser(ctx context.Context, pool *pgxpool.Pool, sessionHash string) (int64, error) {
	findUserQuery := `select user_id from sessions 
						where token_hash=$1 and expires_at > now() and revoked_at is NULL`
	var userID int64
	err := pool.QueryRow(ctx, findUserQuery, sessionHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, pgx.ErrNoRows
		}
		return 0, fmt.Errorf("error in finding user from session: %w", err)
	}
	return userID, nil
}
