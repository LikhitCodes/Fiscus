package database

import (
	"context"
	"errors"
	"fmt"

	//"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func FindGoogleUser(ctx context.Context, pool *pgxpool.Pool, googleSub string)(int64,bool,error){
	var usrId int64

	query :=	`select user_id 
				from auth_identities 
				where provider =  'google' and provider_user_id = $1`

	err := pool.QueryRow(ctx,query,googleSub).Scan(&usrId)
	if err != nil{
		//User Dosent exist
		if errors.Is(err,pgx.ErrNoRows){
			return 0,false,nil
		}
		//in case of actual query execution error
		return 0,false,fmt.Errorf("Finding Google User : %w",err)
	}
	return usrId,true,nil
}
