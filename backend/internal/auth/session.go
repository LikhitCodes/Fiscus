package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fiscus/backend/internal/database"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GenerateSessionToken()(string,error){
	b := make([]byte,32)
	_, err := rand.Read(b)
	if err!=nil{
		return "",fmt.Errorf("Error in generating random 32 byte token: %w",err)
	}
	base64String := base64.RawURLEncoding.EncodeToString(b)

	return base64String,nil
}

func HashSessionToken(token string)(string){
	tokenBytes := []byte(token)
	hash := sha256.Sum256(tokenBytes)
	hashString := hex.EncodeToString(hash[:])
	return hashString
}

//create and return session
func CreateSession(ctx context.Context,pool *pgxpool.Pool, userID int64)(string,time.Time,error){
	sessionString,err := GenerateSessionToken()
	if err!=nil{
		return "",time.Time{},fmt.Errorf("Error in creating session token: %w",err)
	}
	sessionHash := HashSessionToken(sessionString)
	expiresAt := time.Now().Add(7*24*time.Hour)
	err = database.StoreSession(ctx,pool,userID,sessionHash,expiresAt) //call function to store sessionhash in DB
	if err!= nil{
		return "",time.Time{},fmt.Errorf("Error in storing the session hash to DB :%w",err)
	}
	return sessionString,expiresAt,nil
}