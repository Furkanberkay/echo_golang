package main

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

func userHandler(c echo.Context) error {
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

	return c.String(http.StatusOK, "user endpointine get isteği yapıldı")
}

func mainHandler(c echo.Context) error {
	return c.String(http.StatusOK, "main endpointine get isteği yapıldı")
}

func main() {
	e := echo.New()

	e.GET("/main", mainHandler)
	e.GET("/user:data", userHandler)

	e.Logger.Fatal(e.Start(":8080"))
	fmt.Println("selam")
}
