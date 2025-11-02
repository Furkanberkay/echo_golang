package main

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

type User struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
}

func getUser(c echo.Context) error {
	dataType := c.Param("data")
	username := c.QueryParam("username")
	name := c.QueryParam("name")
	surname := c.QueryParam("surname")

	if dataType == "string" {
		return c.String(http.StatusOK, fmt.Sprintf("Username: %s, Name: %s, Surname : %s", username, name, surname))
	}

	if dataType == "json" {
		jsonMap := map[string]string{"username": username, "surname": surname, "name": name}

		return c.JSON(http.StatusOK, jsonMap)
	}

	return c.String(http.StatusBadRequest, "json veya string veri olarak istek yapınız")
}

func mainHandler(c echo.Context) error {
	return c.String(http.StatusOK, "main endpointine get isteği yapıldı")
}

func addUser(c echo.Context) error {
	var user User

	err := c.Bind(&user)
	if err != nil {
		return err
	}

	fmt.Println(user.Surname)
	fmt.Println(user.Name)
	return c.String(http.StatusOK, "başarılı")

}

func setHeader(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		contentType := c.Request().Header.Get("Content-Type")

		if contentType == "application/json" {
			return next(c)

		} else {
			return c.String(http.StatusBadRequest, "lütfen json isteği yapınız")
		}
	}
}
func main() {
	fmt.Println("çalıştı")
	e := echo.New()
	e.Use(setHeader)
	e.GET("/main", mainHandler)
	e.GET("/user/:data", getUser)
	e.POST("/user", addUser)

	e.Logger.Fatal(e.Start(":8080"))
}
