package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v3"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/middleware"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/migrations"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/routes"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/config"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/database"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupCtx, cancel := context.WithTimeout(context.Background(), database.StartupConnectionTimeout)
	defer cancel()

	err = migrations.RunMigrations(startupCtx, cfg)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "ODS Quiz Initiatives Microservice",
	})

	routes.SetupInternal(app, cfg.ServiceToken)

	app.Use(middleware.RequireOrigin(cfg.OriginToken))

	logos, err := storage.New(context.Background(), cfg.StorageBucket)
	if err != nil {
		log.Printf("logo storage unavailable: %v", err)
	}

	routes.Setup(app, cfg, logos)

	log.Fatal(app.Listen(":" + cfg.Port))
}
