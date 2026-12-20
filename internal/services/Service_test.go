package services

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"gorm.io/gorm"
)

const (
	ownerID     = "owner"
	otherUserID = "other"
	suspendedID = "suspended"
)

type fakeRepository struct {
	ones        map[string]models.Initiative
	photos      *fakePhotos
	deleted     []string
	usersFailed bool
	// guardians maps an approved dependent to their guardian.
	guardians map[string]string
}

func (r *fakeRepository) CreateOne(one *models.Initiative) (*models.Initiative, error) {
	return one, nil
}

func (r *fakeRepository) ReadActiveOnes() ([]models.Initiative, error) {
	return nil, nil
}

func (r *fakeRepository) ReadOnesByOwner(owner string) ([]models.Initiative, error) {
	ones := []models.Initiative{}
	for _, one := range r.ones {
		if one.Owner == owner {
			ones = append(ones, one)
		}
	}
	slices.SortFunc(ones, func(a, b models.Initiative) int { return strings.Compare(a.ID, b.ID) })
	return ones, nil
}

func (r *fakeRepository) ReadOneByID(id string) (*models.Initiative, error) {
	one, ok := r.ones[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}

	return &one, nil
}

func (r *fakeRepository) ReadOneByEmail(string) (*models.Initiative, error) {
	return nil, gorm.ErrRecordNotFound
}

func (r *fakeRepository) UpdateOne(one *models.Initiative, _ ...string) (*models.Initiative, error) {
	return one, nil
}

func (r *fakeRepository) DeleteOne(id string) ([]string, error) {
	r.deleted = append(r.deleted, id)
	return r.photos.deleteInitiative(id), nil
}

func (r *fakeRepository) IsUserSuspended(id string) (bool, error) {
	if r.usersFailed {
		return false, errors.New("database unavailable")
	}

	return id == suspendedID, nil
}

func (r *fakeRepository) IsApprovedDependent(guardianID, userID string) (bool, error) {
	return r.guardians[userID] == guardianID && guardianID != "", nil
}

func newService() (*Service, *fakeRepository) {
	suspendedAt := time.Now()
	repo := &fakeRepository{ones: map[string]models.Initiative{
		"active":       {ID: "active", Owner: ownerID},
		"hidden":       {ID: "hidden", Owner: ownerID, SuspendedAt: &suspendedAt},
		"from-blocked": {ID: "from-blocked", Owner: suspendedID},
	}}
	repo.photos = &fakePhotos{repo: repo, rows: map[string]models.InitiativePhoto{}}

	return &Service{
		Repo:    repo,
		Members: newFakeMembers(),
		Logos:   &fakeLogos{repo: repo},
		Photos:  repo.photos,
		Storage: &fakeStorage{objects: map[string][]byte{}},
	}, repo
}

func assertCode(t *testing.T, err error, want apperrors.Code) {
	t.Helper()

	if want == "" {
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		return
	}

	appErr, ok := apperrors.From(err)
	if !ok || appErr.Code != want {
		t.Fatalf("err = %v, want code %s", err, want)
	}
}

// validInitiative returns an initiative whose fields pass every validation.
func validInitiative() *models.Initiative {
	return &models.Initiative{
		Name:       "Horta Comunitária Viva",
		Type:       "Sociedade Civil",
		ActingArea: "Centro, Nova Friburgo - RJ",
		Impact:     120,
		MainODS:    2,
		EmailOwner: "contato@hortaviva.org.br",
		Address:    "Rua das Flores, 10 - Centro",
		CEP:        "28625548",
		City:       "Nova Friburgo",
		State:      "RJ",
		Lat:        -22.28,
		Lon:        -42.53,
	}
}

func TestCreateOneTakesOwnerFromTokenAndBlocksSuspendedUsers(t *testing.T) {
	service, _ := newService()

	one := validInitiative()
	one.Owner = otherUserID
	created, err := service.CreateOne(ownerID, one)
	assertCode(t, err, "")
	if created.Owner != ownerID {
		t.Fatalf("Owner = %q, want %q", created.Owner, ownerID)
	}

	_, err = service.CreateOne(suspendedID, validInitiative())
	assertCode(t, err, apperrors.CodeAccountSuspended)
}

func TestGetOneByIDHidesSuspendedInitiativesFromOthers(t *testing.T) {
	service, _ := newService()

	tests := []struct {
		userID, id string
		want       apperrors.Code
	}{
		{otherUserID, "active", ""},
		{ownerID, "hidden", ""},
		{otherUserID, "hidden", apperrors.CodeInitiativeNotFound},
		{otherUserID, "missing", apperrors.CodeInitiativeNotFound},
	}

	for _, test := range tests {
		_, err := service.GetOneByID(test.userID, test.id)
		assertCode(t, err, test.want)
	}
}

func TestChangesNeedAnActiveOwner(t *testing.T) {
	tests := []struct {
		userID, id string
		want       apperrors.Code
	}{
		{ownerID, "active", ""},
		{ownerID, "hidden", ""},
		{otherUserID, "active", apperrors.CodeForbidden},
		{suspendedID, "from-blocked", apperrors.CodeAccountSuspended},
		{ownerID, "missing", apperrors.CodeInitiativeNotFound},
	}

	for _, test := range tests {
		service, repo := newService()

		_, err := service.UpdateOne(test.userID, &models.Initiative{ID: test.id, Name: "changed"})
		assertCode(t, err, test.want)

		err = service.DeleteOne(test.userID, test.id)
		assertCode(t, err, test.want)

		if deleted := len(repo.deleted) > 0; deleted != (test.want == "") {
			t.Fatalf("%s deleting %s: deleted = %v", test.userID, test.id, deleted)
		}
	}
}

func TestSuspensionLookupFailureIsInternal(t *testing.T) {
	service, repo := newService()
	repo.usersFailed = true

	_, err := service.CreateOne(ownerID, validInitiative())
	assertCode(t, err, apperrors.CodeInternalError)
}
