package main

import (
	"log"

	"watchpilot/internal/platform/config"
	"watchpilot/internal/server"
)

func main() {
	config.Load()

	app, err := server.New()
	if err != nil {
		log.Fatalf("failed to bootstrap server: %v", err)
	}

	log.Fatal(app.Listen(":" + config.Current.Port))
}
