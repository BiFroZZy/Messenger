package main

import (
	"Messanger/cmd/server"
	"Messanger/internal/logger"
	"Messanger/internal/configs"
	"Messanger/internal/repository"
)

func main(){
	logger := logger.Logger()
	r, err := repository.NewRepo()
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}
	defer r.Close()
	cfg, err := configs.Load()
	if err != nil{
		logger.Err(err).Msg("Error occured")
	}
	srv := server.New(cfg, r)
	if err := srv.Start(); err!=nil{
		logger.Err(err).Msg("Error occured")
	}
	logger.Info().Msg("Starting App")
}
