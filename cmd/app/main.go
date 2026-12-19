package main

import (
	"Messenger/cmd/server"
	"Messenger/internal/logger"
	"Messenger/internal/configs"
	"Messenger/internal/repository"
)

func main(){
	logger := logger.Logger()
	
	cfg, err := configs.Load()
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}

	r, err := repository.NewRepo(cfg)
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}
	defer r.Close()
	
	srv := server.New(cfg, r)
	if err := srv.Start(); err!=nil{
		logger.Err(err).Msg("Error occured")
	}
	logger.Info().Msg("Starting App")
}