package jwt

import (
	
	"time"

	"github.com/golang-jwt/jwt/v5"

	"Messenger/internal/models"
	"Messenger/internal/configs"
)

func GenerateToken(user models.User, cfg configs.Config) (string, error){
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp": time.Now().Add(time.Hour*24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)		
	return token.SignedString(cfg.SECRET_KEY)
}	

func ParseToken(tokenString string, cfg configs.Config) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return cfg.SECRET_KEY, nil
	})
}
