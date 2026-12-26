package userservice

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"Messenger/internal/models"
)

type UserRepository interface {
	FindUserByName(ctx context.Context, username string) (models.User, error)
	CreateUser(ctx context.Context, username, hashPassword string) error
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
	ctx := context.Background()
	var (
		pass string
		username string
	)
	hashPass, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil{
		return err
	}
	stringPass := string(hashPass)
	if err := s.users.CreateUser(ctx, username, stringPass); err!=nil{
		return err
	}

	return nil
}
func (s *UserService) Auth(c echo.Context) error{ 
	if c.Request().Method != http.MethodPost {
        return c.Redirect(http.StatusFound, "/auth")
    }
	var username, gotPass string
	user, err := s.users.FindUserByName(context.Background(), username)
	if err != nil{
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashPasssword), []byte(gotPass)); err != nil{
		return err
	}

	return nil
}