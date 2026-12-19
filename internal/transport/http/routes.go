package http

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"Messenger/internal/websocket"
	"Messenger/internal/mail"
	s "Messenger/internal/service"
)

func SetRoutes(e *echo.Echo, usrRepo s.UserRepository){
	e.GET("/", func(c echo.Context) error {
		return c.Redirect(http .StatusPermanentRedirect, "/auth")
	})

	e.GET("/api/history", func(c echo.Context) error{
		websocket.GetHistory(c)
		return nil
	})
	service := s.NewUserService(usrRepo)
	users := e.Group("/users/:id")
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

	e.GET("/mails", showEnterMail)
	e.POST("/mails/post", mail.SendWithGomail)

	e.GET("/codes", showCheckCode)
	e.POST("/codes/post", mail.CheckCode)
	
	
}