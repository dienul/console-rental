package main

import (
	"context"
	"fmt"
	"log"

	"game-console-rental/internal/config"
	"game-console-rental/internal/external/rawg"
)

func main() {
	cfg, err := config.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	rawgClient := rawg.NewClient(
		cfg.RAWGBaseURL,
		cfg.RAWGAPIKey,
	)

	result, err := rawgClient.GetParentPlatforms(
		context.Background(),
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("RAWG API connected successfully")
	fmt.Println("Total parent platforms:", result.Count)

	for _, parent := range result.Results {

		if parent.Name != "PlayStation" &&
			parent.Name != "Xbox" &&
			parent.Name != "Nintendo" {
			continue
		}

		fmt.Println("\nCategory:", parent.Name)

		for _, platform := range parent.Platforms {
			fmt.Printf(
				"ID: %d | Name: %s\n",
				platform.ID,
				platform.Name,
			)
		}
	}
}
