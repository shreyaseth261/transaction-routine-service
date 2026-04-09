package main

import (
	"log"

	"github.com/shreyaseth/transaction-routine/internal/config"
	"github.com/shreyaseth/transaction-routine/internal/server"
)

func main() {
	cfg := config.MustLoad()

	app, err := server.NewApp(cfg)
	if err != nil {
		log.Fatalf("bootstrap application: %v", err)
	}
	defer app.Close()

	if err := app.Run(); err != nil {
		log.Fatalf("run application: %v", err)
	}
}
