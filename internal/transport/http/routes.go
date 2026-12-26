package http

import (
	"net/http"
	s "Messenger/internal/service"
	"Messenger/internal/websocket"
	

	"github.com/labstack/echo/v4"
)

func SetRoutes(e *echo.Echo, usrRepo s.UserRepository){
	service := s.NewUserService(usrRepo)
	e.GET("/", func(c echo.Context) error {
		return c.Redirect(http .StatusPermanentRedirect, "/auth")
	})
	e.GET("/api/history", func(c echo.Context) error{
		websocket.GetHistory(c)
		return nil
	})
	users := e.Group("/users/:id", AuthMiddlewareWithKJWT)
	users.GET("/home", homePage)
	users.GET("/contacts", contactsPage)
	users.GET("/about", aboutPage)
	users.GET("/chat", chatPage)
	users.GET("/ws", func(c echo.Context) error {
		websocket.HandleConnections(c)
		return nil
	})
	e.GET("/auth", showAuthPage)
	e.POST("/auth/post", service.Auth)

	e.GET("/reg", showRegPage)
	e.POST("/reg/post", service.Registrate)
}