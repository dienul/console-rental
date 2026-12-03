package main

import (
	"fmt"
	"log"

	"game-console-rental/internal/config"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Application configuration loaded")
	fmt.Println("App Name:", cfg.AppName)
	fmt.Println("Environment:", cfg.AppEnv)
	fmt.Println("Port:", cfg.Port)
	fmt.Println("Database Host:", cfg.DBHost)
	fmt.Println("Database Name:", cfg.DBName)
	fmt.Println("JWT Expiration Hours:", cfg.JWTExpirationHours)
}
