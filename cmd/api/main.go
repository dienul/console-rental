package main

import (
	"log"

	"game-console-rental/internal/app"
)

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
		return
	}
}
