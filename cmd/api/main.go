package main

import (
	"log"
	"os"

	"game-console-rental/internal/app"
)

// @title Game Console Rental API
// @version 1.0
// @description Rent game consoles using an account balance funded by manually verified transfers.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter Bearer followed by a space and your JWT.
func main() {
	application, err := app.NewApp()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := application.DB.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	log.Println("Application configuration loaded")
	log.Println("Database connected successfully")
	log.Println("Starting server on port:", application.Config.Port)

	if err := application.Router.Run(
		":" + application.Config.Port,
	); err != nil {
		log.Printf("Failed to start server: %v", err)
		sqlDB.Close()
		os.Exit(1)
	}
}
