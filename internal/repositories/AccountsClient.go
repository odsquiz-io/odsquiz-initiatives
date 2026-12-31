package repositories

import (
	"net/url"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"github.com/kauanpecanha/odsquiz-initiatives/pkg/serviceclient"
	"gorm.io/gorm"
)

// Accounts reads accounts from the auth service, the only one with access to their table.
type Accounts struct {
	client *serviceclient.Client
}

func NewAccounts(client *serviceclient.Client) *Accounts {
	return &Accounts{client: client}
}

func (a *Accounts) find(id string) (*models.MemberAccount, error) {
	var account models.MemberAccount
	err := a.client.Get("/internal/users/"+url.PathEscape(id), &account)
	return accountResult(&account, err)
}

func (a *Accounts) findByEmail(email string) (*models.MemberAccount, error) {
	var account models.MemberAccount
	err := a.client.Post("/internal/users/find", map[string]string{"email": email}, &account)
	return accountResult(&account, err)
}

// people returns the accounts that exist among the ids.
func (a *Accounts) people(ids []string) (map[string]models.MemberUser, error) {
	people := make(map[string]models.MemberUser, len(ids))
	if len(ids) == 0 {
		return people, nil
	}

	var found []models.MemberUser
	if err := a.client.Post("/internal/users/lookup", models.IDsRequest{IDs: ids}, &found); err != nil {
		return nil, err
	}
	for _, person := range found {
		people[person.ID] = person
	}
	return people, nil
}

func (a *Accounts) isApprovedDependent(guardianID, userID string) (bool, error) {
	var answer struct {
		Approved bool `json:"approved"`
	}
	path := "/internal/users/" + url.PathEscape(guardianID) + "/dependents/" + url.PathEscape(userID)
	err := a.client.Get(path, &answer)
	return answer.Approved, err
}

func accountResult(account *models.MemberAccount, err error) (*models.MemberAccount, error) {
	if serviceclient.HasCode(err, "user_not_found") {
		return nil, gorm.ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	return account, nil
}
