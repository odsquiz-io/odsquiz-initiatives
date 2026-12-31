package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/handlers"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/middleware"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/repositories"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/services"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/config"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/database"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/serviceclient"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/storage"
)

func Setup(app *fiber.App, cfg *config.Config, logos storage.Storage) {
	db := database.DB.Db
	accounts := repositories.NewAccounts(serviceclient.New(cfg.AuthURL, cfg.ServiceToken))
	service := &services.Service{
		Repo:    repositories.NewRepo(db, accounts),
		Members: repositories.NewMembersRepo(db, accounts),
		Logos:   repositories.NewLogoRepo(db),
		Photos:  repositories.NewPhotosRepo(db),
		Storage: logos,
	}
	handler := &handlers.Handler{
		Service: service,
	}

	app.Get("/", func(c fiber.Ctx) error { return c.SendString("Hello, world!") })
	app.Get("/health", func(c fiber.Ctx) error { return c.SendString("ok") })
	// protected routes (can be used ONLY with bearer token)
	app.Post("/api/initiatives", middleware.Protected(), handler.CreateOne)
	app.Get("/api/initiatives", middleware.Protected(), handler.GetAllOnes)
	// literal segments must stay before /:id, which would otherwise capture them
	app.Get("/api/initiatives/mine", middleware.Protected(), handler.GetMine)
	RegisterMembers(app, handler)
	RegisterPhotos(app, handler)
	app.Get("/api/initiatives/:id", middleware.Protected(), handler.GetOneByID)
	app.Patch("/api/initiatives/:id", middleware.Protected(), handler.UpdateOne)
	app.Delete("/api/initiatives/:id", middleware.Protected(), handler.DeleteOne)
	app.Post("/createOne", middleware.Protected(), handler.CreateOne)
	app.Get("/getAllOnes", middleware.Protected(), handler.GetAllOnes)
	app.Get("/getOneById/:id", middleware.Protected(), handler.GetOneByID)
	app.Patch("/updateOne/:id", middleware.Protected(), handler.UpdateOne)
	app.Delete("/deleteOne/:id", middleware.Protected(), handler.DeleteOne)

	app.Use(func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusNotFound) })
}
