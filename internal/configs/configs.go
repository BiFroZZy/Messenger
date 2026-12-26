package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	"Messenger/internal/logger"
)

type Config struct{
	ServerPort 		string `envconfig:"SERVER_PORT"`
	POST_USER 		string `envconfig:"POST_USER"`
	POST_PASSWORD 	string `envconfig:"OIST_PASSWORD"`
	POST_HOST 		string `envconfig:"POST_HOST"`
	POST_PORT 		string `envconfig:"POST_PORT"`
	POST_DB 		string `envconfig:"POST_DB"`
	REDIS_PORT 		string `envconfig:"REDIS_PORT"`
	SECRET_KEY 		string `envconfig:"SECRET_KEY"`
}

func Load() (*Config, error){
	var cfg Config
	logger := logger.Logger()
	if err := godotenv.Load(); err != nil{
		logger.Err(err).Msg("Couldn't get .env")
		panic(err)
	}
	if err := envconfig.Process("", &cfg); err != nil{
		logger.Err(err).Msg("Error loading .env file")
		panic(err)
	}
	return &cfg, nil
}