package http

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

// Домашняя страница
func homePage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "Home", map[string]interface{}{
		"Title": "Home page",
	})
}
// Страница о самом Месседжере
func aboutPage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "About", map[string]interface{}{
		"Title": "About",
	})
}
func contactsPage(c echo.Context) error{
	return c.Render(http.StatusOK, "Contacts", map[string]interface{}{
		"Title": "Contacts",
	})
}
// Страница чата
func chatPage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "Chat", map[string]interface{}{
		"Title": "Chat",
	})
}
// Функция, показывающая страницу регистрации
func showRegPage(c echo.Context) error{ 
	return c.Render(http.StatusOK, "Registration", map[string]interface{}{
        "Title": "Registration",
        "Error": "", 
    })
}
func showEnterMail(c echo.Context) error{
	return c.Render(http.StatusOK, "Entermail", map[string]interface{}{
        "Title": "Registration",
        "Error": "", 
    })
}
func showCheckCode(c echo.Context) error{
	return c.Render(http.StatusOK, "Sending code", map[string]interface{}{
        "Title": "Registration",
        "Error": "Wrong mail!", 
    })
}
// Функция, показывающая страницу авторизации
func showAuthPage(c echo.Context) error { 
	 return c.Render(http.StatusOK, "Authorization", map[string]interface{}{
        "Title": "Authorization",
        "Error": "", 
    })
}