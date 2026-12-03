package main

import (
	"log"

	"game-console-rental/internal/config"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Application configuration loaded")

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully")
	log.Println("Database name:", cfg.DBName)

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	defer sqlDB.Close()
}
