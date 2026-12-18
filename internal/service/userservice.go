package userservice

import (
	"net/http"
	"context"
	"github.com/labstack/echo/v4"

	"Messanger/internal/models"
)

type UserRepository interface {
	FindUserByName(ctx context.Context, username string) (models.User, error)
	CreateUser(ctx context.Context, username, password string) error
}

type UserService struct{
	users UserRepository
}

func NewUserService(users UserRepository) *UserService{
	return &UserService{
		users: users,
	}
}

func (s *UserService) Registrate(c echo.Context) error { 	
	if c.Request().Method != http.MethodPost{
		return c.Redirect(http.StatusFound, "/reg")
	}

	
	return nil
}
func (s *UserService) Auth(c echo.Context) error{ 
	if c.Request().Method != http.MethodPost {
        return c.Redirect(http.StatusFound, "/auth")
    }


	return nil
}