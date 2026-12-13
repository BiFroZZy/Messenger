package repository

import (
	"context"
	"fmt"
	"os"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	"Messanger/internal/logger"
	"Messanger/internal/models"
)

type Repository struct{
	pgxpool 	*pgxpool.Pool
	logger 		zerolog.Logger
	ctx 		context.Context
}
 
func NewRepo() (*Repository, error){
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",os.Getenv("POST_USER"),os.Getenv("POST_PASSWORD"),os.Getenv("POST_HOST"),os.Getenv("POST_PORT"),os.Getenv("POST_DB"))
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil{
		return nil,err
	}
	logger := logger.Logger()
	return &Repository{
		pgxpool: 	pool,
		logger: 	logger,
		ctx:		ctx,
	}, nil
}

func (r *Repository) Close(){
	r.pgxpool.Close()
}

// Запись информации о клиенте в базу данных
func (r *Repository) CreateUser(username, password string) error{
	_, err := r.pgxpool.Exec(context.Background(), "INSERT INTO data_user (uuid, username, password, created_at) VALUES ($1, $2, $3 $4)", uuid.New(), username, password, time.Now) 
	if err != nil{
		r.logger.Err(err).Msg("Could not create user")
		return err
	}
	return nil
}

func (r *Repository) FindUserByName(username string) (models.User, error){
	rows, err := r.pgxpool.Query(r.ctx, "select * from data_user where user_id=$1", username)
	if err != nil{
		return nil,err
	}
	defer rows.Close()
	var user models.User
	
	for rows.Next(){
		err := rows.Scan(&user)
		if err != nil{
			return nil, err
		}
	}
	return nil
}