package repositories

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kauanpecanha/odsquiz-initiatives/pkg/serviceclient"
	"gorm.io/gorm"
)

func accountsAnswering(t *testing.T, status int, body string) *Accounts {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return NewAccounts(serviceclient.New(server.URL, "secret"))
}

func TestIsUserSuspendedFailsClosed(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		body      string
		suspended bool
		failed    bool
	}{
		{name: "active", status: http.StatusOK, body: `{"id":"1","suspended_at":null}`},
		{name: "suspended", status: http.StatusOK, body: `{"id":"1","suspended_at":"2026-12-01T10:00:00Z"}`, suspended: true},
		{name: "missing account", status: http.StatusNotFound, body: `{"code":"user_not_found"}`},
		{name: "wrong address", status: http.StatusNotFound, failed: true},
		{name: "refused token", status: http.StatusForbidden, body: `{"code":"forbidden"}`, failed: true},
		{name: "auth failure", status: http.StatusInternalServerError, body: `{"code":"internal_error"}`, failed: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := NewRepo(nil, accountsAnswering(t, test.status, test.body))
			suspended, err := repo.IsUserSuspended("1")
			if suspended != test.suspended || (err != nil) != test.failed {
				t.Fatalf("suspended = %v, err = %v", suspended, err)
			}
		})
	}
}

func TestFindUserMapsMissingAccounts(t *testing.T) {
	repo := NewMembersRepo(nil, accountsAnswering(t, http.StatusNotFound, `{"code":"user_not_found"}`))
	if _, err := repo.FindUser("1"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("err = %v, want record not found", err)
	}
}
