package services

import (
	"testing"
	"time"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/repositories"
	"gorm.io/gorm"
)

type fakeModeration struct {
	repositories.ModerationRepository
	one *models.ModeratedInitiative
}

func (r *fakeModeration) Moderate(id string, apply func(*time.Time) (*models.SuspensionRequest, error)) (*models.ModeratedInitiative, error) {
	if r.one.ID != id {
		return nil, gorm.ErrRecordNotFound
	}
	suspension, err := apply(r.one.SuspendedAt)
	if err != nil {
		return nil, err
	}
	r.one.SuspendedAt = nil
	if suspension != nil {
		r.one.SuspendedAt = &suspension.SuspendedAt
	}
	return r.one, nil
}

func TestModerationSuspendsAndReactivatesOnce(t *testing.T) {
	service := &ModerationService{Repo: &fakeModeration{one: &models.ModeratedInitiative{ID: "one"}}}
	request := models.SuspensionRequest{Reason: "dados falsos", SuspendedAt: time.Now()}

	_, err := service.Reactivate("one")
	assertCode(t, err, apperrors.CodeNotSuspended)
	_, err = service.Suspend("missing", request)
	assertCode(t, err, apperrors.CodeInitiativeNotFound)
	_, err = service.Suspend("one", models.SuspensionRequest{SuspendedAt: time.Now()})
	assertCode(t, err, apperrors.CodeInvalidRequest)

	one, err := service.Suspend("one", request)
	if err != nil || one.SuspendedAt == nil {
		t.Fatalf("suspension failed: %+v, %v", one, err)
	}
	_, err = service.Suspend("one", request)
	assertCode(t, err, apperrors.CodeAlreadySuspended)

	one, err = service.Reactivate("one")
	if err != nil || one.SuspendedAt != nil {
		t.Fatalf("reactivation failed: %+v, %v", one, err)
	}
}
