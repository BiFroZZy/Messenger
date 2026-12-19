package http

import(
	"os"
	"net/http"
	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/echo/v4"
)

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