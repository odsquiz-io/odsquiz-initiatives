package services

import (
	"slices"
	"time"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/repositories"
)

const maxModerationPageSize = 100

var metricsIntervals = []string{"day", "week", "month"}

// ModerationService answers the admin service, which has no access to the initiatives' tables.
type ModerationService struct {
	Repo    repositories.ModerationRepository
	Metrics repositories.MetricsRepository
}

func (s *ModerationService) List(filter models.ModerationFilter) (*models.ModerationPage, error) {
	if filter.Limit < 1 || filter.Limit > maxModerationPageSize || filter.Offset < 0 {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidRequest, nil)
	}
	return s.Repo.List(filter)
}

func (s *ModerationService) Suspend(id string, request models.SuspensionRequest) (*models.ModeratedInitiative, error) {
	if request.Reason == "" || request.SuspendedAt.IsZero() {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidRequest, nil)
	}

	return s.moderate(id, func(suspendedAt *time.Time) (*models.SuspensionRequest, error) {
		if suspendedAt != nil {
			return nil, apperrors.Conflict(apperrors.CodeAlreadySuspended, nil)
		}
		return &request, nil
	})
}

func (s *ModerationService) Reactivate(id string) (*models.ModeratedInitiative, error) {
	return s.moderate(id, func(suspendedAt *time.Time) (*models.SuspensionRequest, error) {
		if suspendedAt == nil {
			return nil, apperrors.Conflict(apperrors.CodeNotSuspended, nil)
		}
		return nil, nil
	})
}

func (s *ModerationService) moderate(id string, apply func(*time.Time) (*models.SuspensionRequest, error)) (*models.ModeratedInitiative, error) {
	initiative, err := s.Repo.Moderate(id, apply)
	if _, ok := apperrors.From(err); ok {
		return nil, err
	}
	return initiative, mapNotFound(err, apperrors.CodeInitiativeNotFound)
}

func (s *ModerationService) Series(filter models.MetricsFilter) ([]models.MetricsPoint, error) {
	if !slices.Contains(metricsIntervals, filter.Interval) {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidRequest, nil)
	}
	return s.Metrics.Series(filter)
}
