package database

import (
	"context"

	//"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(ctx context.Context,databaseUrl string)(*pgxpool.Pool,error){
	pool,err := pgxpool.New(ctx,databaseUrl)
	if err!=nil{
		return nil,err
	}

	err = pool.Ping(ctx)
	if err!=nil{
		return nil,err
	}

	return pool,nil
}