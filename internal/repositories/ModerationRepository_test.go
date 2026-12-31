package repositories

import (
	"slices"
	"strings"
	"testing"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestModerationFiltersAreBound(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost user=test dbname=test"), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               logger.Discard,
	})
	if err != nil {
		t.Fatal(err)
	}

	malicious := "x'); DROP TABLE users; --"
	repo := &moderationRepository{DB: db}
	statement := repo.filter(models.ModerationFilter{
		Query: malicious + "%_", OwnerIDs: []string{"a", "b"}, Status: models.StatusSuspended, MainODS: 3, Type: malicious, State: "SP",
	}).Find(&[]models.ModeratedInitiative{}).Statement

	if strings.Contains(statement.SQL.String(), "DROP TABLE") {
		t.Fatalf("user input leaked into SQL: %s", statement.SQL.String())
	}
	if !strings.Contains(statement.SQL.String(), "suspended_at IS NOT NULL") {
		t.Fatalf("status filter missing: %s", statement.SQL.String())
	}
	if !slices.Contains(statement.Vars, any(`%x'); DROP TABLE users; --\%\_%`)) || !slices.Contains(statement.Vars, any(malicious)) {
		t.Fatalf("expected escaped and exact values as parameters, got %v", statement.Vars)
	}
}
