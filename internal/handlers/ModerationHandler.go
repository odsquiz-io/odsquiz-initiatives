package handlers

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/services"
)

// ModerationHandler serves the internal routes, called only by the admin service. Searches travel in
// the body, so names and e-mails stay out of the request logs.
type ModerationHandler struct {
	Service *services.ModerationService
}

func (h *ModerationHandler) List(c fiber.Ctx) error {
	return withBody(c, h.Service.List)
}

func (h *ModerationHandler) Names(c fiber.Ctx) error {
	return withBody(c, func(request models.IDsRequest) ([]models.InitiativeName, error) {
		return h.Service.Repo.Names(request.IDs)
	})
}

func (h *ModerationHandler) CountByOwner(c fiber.Ctx) error {
	return withBody(c, func(request models.IDsRequest) ([]models.OwnerCount, error) {
		return h.Service.Repo.CountByOwner(request.IDs)
	})
}

func (h *ModerationHandler) Suspend(c fiber.Ctx) error {
	return withBody(c, func(request models.SuspensionRequest) (*models.ModeratedInitiative, error) {
		return h.Service.Suspend(c.Params("id"), request)
	})
}

func (h *ModerationHandler) Reactivate(c fiber.Ctx) error {
	initiative, err := h.Service.Reactivate(c.Params("id"))
	return respond(c, initiative, err)
}

func (h *ModerationHandler) MetricsOverview(c fiber.Ctx) error {
	return withBody(c, h.Service.Metrics.Overview)
}

func (h *ModerationHandler) MetricsSeries(c fiber.Ctx) error {
	return withBody(c, h.Service.Series)
}

func (h *ModerationHandler) MetricsGoals(c fiber.Ctx) error {
	return withBody(c, h.Service.Metrics.Goals)
}

func (h *ModerationHandler) MetricsPlaces(c fiber.Ctx) error {
	return withBody(c, h.Service.Metrics.Places)
}

func (h *ModerationHandler) MetricsTypes(c fiber.Ctx) error {
	return withBody(c, h.Service.Metrics.Types)
}

func withBody[Request, Result any](c fiber.Ctx, handle func(Request) (Result, error)) error {
	var request Request
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return respondError(c, apperrors.BadRequest(apperrors.CodeInvalidRequest, err))
	}

	result, err := handle(request)
	return respond(c, result, err)
}

func respond(c fiber.Ctx, result any, err error) error {
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(result)
}
