package http

import (
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"Messenger/internal/configs"
	auth "Messenger/internal/jwt"
)

func AuthMiddlewareWithKJWT(next echo.HandlerFunc) echo.HandlerFunc{
	return func(c echo.Context) error{
		var cfg configs.Config
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			http.Error(c.Response().Writer, "Токен не предоставлен", http.StatusUnauthorized)
			return nil 
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := auth.ParseToken(tokenString, cfg)
		if err != nil && !token.Valid {
			http.Error(c.Response().Writer, "Неверный токен", http.StatusUnauthorized)
			return err
		}
		return next(c)
	}
}

func MiddlewareSessions(next echo.HandlerFunc) echo.HandlerFunc{ // Создаем Middleware для сессии
	return func(c echo.Context) error{
		var store = sessions.NewCookieStore([]byte(os.Getenv("SECRET_KEY")))
		store.Options = &sessions.Options{
			HttpOnly: true,
			Secure: false,
			MaxAge: 0,
		}
		session, _ := store.Get(c.Request(), "genesis-auth")
		c.Set("session", session)
		return next(c)
	}	
}
func StartMiddlewares(e *echo.Echo){
	e.Use(MiddlewareSessions)
	e.Use(middleware.Logger()) // Middleware
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete}, // CORS для разрешения с браузера 
	}))
}