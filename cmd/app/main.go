package main

import (
	"Messanger/cmd/server"
	"Messanger/internal/repository"
	"Messanger/internal/logger"
	"Messanger/internal/configs"
)

func main(){
	logger := logger.Logger()
	cfg, err := configs.Load()
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}
	repository.InitDB()
	srv := server.New(cfg)
	if err := srv.Start(); err!=nil{
		logger.Err(err).Msg("Error occured")
	}
}
