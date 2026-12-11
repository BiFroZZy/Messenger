package http

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

// Домашняя страница
func homePage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "home", map[string]interface{}{
		"Title": "Home page",
	})
}
// Страница о самом Месседжере
func aboutPage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "about", map[string]interface{}{
		"Title": "About",
	})
}
func contactsPage(c echo.Context) error{
	return c.Render(http.StatusOK, "contacts", map[string]interface{}{
		"Title": "Contacts",
	})
}
// Страница чата
func chatPage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "chat", map[string]interface{}{
		"Title": "Chat",
	})
}
// Функция, показывающая страницу регистрации
func showRegPage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "registration", map[string]interface{}{
        "Title": "Registration",
        "Error": "", 
    })
}
func showEnterMail(c echo.Context) error{
	return c.Render(http.StatusOK, "entermail", map[string]interface{}{
        "Title": "Registration",
        "Error": "", 
    })
}
func showCheckCode(c echo.Context) error{
	return c.Render(http.StatusOK, "sendingcode", map[string]interface{}{
        "Title": "Registration",
        "Error": "Wrong mail!", 
    })
}
// Функция, показывающая страницу авторизации
func showAuthPage(c echo.Context) error { 
	 return c.Render(http.StatusOK, "authorization", map[string]interface{}{
        "Title": "Authorization",
        "Error": "", 
    })
}