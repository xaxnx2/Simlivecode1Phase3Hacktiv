package main

import (
	handler "simlivecode11/Handler"
	repository "simlivecode11/Repository"
	service "simlivecode11/Service"
	"simlivecode11/config"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	db, _ := config.CONNECTDB()
	gamecol := db.Database("GameSimlivecode").Collection("Games")
	gameRepo := repository.NewGameRepo(*gamecol)
	gameServ := service.NewGameServ(gameRepo)
	gameHand := handler.NewGameHandler(gameServ)

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.POST("/games", gameHand.Create)
	e.GET("/games", gameHand.Get)
	e.GET("/games-id", gameHand.GetById)
	e.PUT("/games", gameHand.Update)
	e.DELETE("/games", gameHand.Delete)

	// Start Server
	e.Logger.Fatal(e.Start(":8080"))
}
