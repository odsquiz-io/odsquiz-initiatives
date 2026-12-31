package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/handlers"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/middleware"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/repositories"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/services"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/database"
)

// SetupInternal registers the routes of the admin service. It must run before RequireOrigin: these
// calls come straight from Cloud Run, and the Worker never forwards /internal.
func SetupInternal(app *fiber.App, serviceToken string) {
	handler := &handlers.ModerationHandler{Service: &services.ModerationService{
		Repo:    repositories.NewModerationRepo(database.DB.Db),
		Metrics: repositories.NewMetricsRepo(database.DB.Db),
	}}

	internal := app.Group("/internal", middleware.RequireService(serviceToken))
	internal.Post("/initiatives/list", handler.List)
	internal.Post("/initiatives/names", handler.Names)
	internal.Post("/initiatives/count-by-owner", handler.CountByOwner)
	internal.Post("/initiatives/:id/suspend", handler.Suspend)
	internal.Post("/initiatives/:id/reactivate", handler.Reactivate)
	internal.Post("/metrics/overview", handler.MetricsOverview)
	internal.Post("/metrics/timeseries", handler.MetricsSeries)
	internal.Post("/metrics/ods", handler.MetricsGoals)
	internal.Post("/metrics/places", handler.MetricsPlaces)
	internal.Post("/metrics/initiative-types", handler.MetricsTypes)
}
