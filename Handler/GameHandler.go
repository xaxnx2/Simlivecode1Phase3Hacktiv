package handler

import (
	"fmt"
	"net/http"
	model "simlivecode11/Model"
	service "simlivecode11/Service"

	"github.com/labstack/echo/v4"
)

type GameHandler struct {
	serv service.GameService
}

func NewGameHandler(serv service.GameService) GameHandler {
	return GameHandler{serv: serv}
}

func (h *GameHandler) Create(c echo.Context) error {
	var game model.Game

	err := c.Bind(&game)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Create(game)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusCreated, game)
}

func (h *GameHandler) Get(c echo.Context) error {

	result, err := h.serv.Get()
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *GameHandler) GetById(c echo.Context) error {
	var game model.Game

	err := c.Bind(&game)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	result, err := h.serv.GetById(game)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *GameHandler) Update(c echo.Context) error {
	var game model.Game

	err := c.Bind(&game)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Update(game)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "updated")
}

func (h *GameHandler) Delete(c echo.Context) error {
	var game model.Game

	err := c.Bind(&game)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Delete(game)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "deleted")
}
