package main

import (
	"example/gitlab-notifications/config"
	"example/gitlab-notifications/internal/app"
	"os"

	log "github.com/sirupsen/logrus"
)

func main() {
	log.SetLevel(log.InfoLevel)
	log.SetOutput(os.Stdout)
	defer recovered()

	cfg, err := config.NewConfig()
	if err != nil {
		log.Printf("Failed to init config: %v\n", err)
		os.Exit(1)
	}

	if err := app.CreateCli(cfg); err != nil {
		log.Printf("Failed to run CLI: %v", err)
		os.Exit(1)
	}

	select {} // bruh
}

func recovered() {
	if r := recover(); r != nil {
		log.Fatalf("recovered from panic: %+v", r)
	}
}
