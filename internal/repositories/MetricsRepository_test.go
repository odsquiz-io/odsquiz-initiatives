package repositories

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type metricsCapturedQuery struct {
	sql  string
	vars []any
}

// metricsDryRunRepository builds the SQL without a database and records each statement.
func metricsDryRunRepository(t *testing.T) (MetricsRepository, *[]metricsCapturedQuery) {
	t.Helper()

	db, err := gorm.Open(postgres.Open("host=localhost user=test dbname=test"), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               logger.Discard,
	})
	if err != nil {
		t.Fatal(err)
	}

	captured := &[]metricsCapturedQuery{}
	err = db.Callback().Row().After("gorm:row").Register("metrics:capture", func(tx *gorm.DB) {
		*captured = append(*captured, metricsCapturedQuery{sql: tx.Statement.SQL.String(), vars: tx.Statement.Vars})
	})
	if err != nil {
		t.Fatal(err)
	}

	return NewMetricsRepo(db), captured
}

const metricsQueryCount = 5

// metricsRunAll builds every metrics query once, in a fixed order.
func metricsRunAll(repo MetricsRepository, filter models.MetricsFilter) {
	_, _ = repo.Overview(filter)
	_, _ = repo.Series(filter)
	_, _ = repo.Goals(filter)
	_, _ = repo.Places(filter)
	_, _ = repo.Types(filter)
}

func metricsFullFilter(from, to *time.Time) models.MetricsFilter {
	return models.MetricsFilter{
		From: from, To: to, State: "SP", City: "São Paulo", ODS: 4, Type: "ONG", Interval: "week",
	}
}

func TestMetricsQueriesBindEveryFilter(t *testing.T) {
	location := time.FixedZone("BRT", -3*60*60)
	from := time.Date(2026, 10, 1, 0, 0, 0, 0, location)
	to := time.Date(2026, 10, 31, 0, 0, 0, 0, location)

	filters := map[string]models.MetricsFilter{
		"empty": {},
		"full":  metricsFullFilter(&from, &to),
	}

	placeholder := regexp.MustCompile(`\$(\d+)`)
	malicious := "x'); DROP TABLE users; --"

	for name, filter := range filters {
		t.Run(name, func(t *testing.T) {
			repo, captured := metricsDryRunRepository(t)
			if name == "full" {
				filter.City = malicious
				filter.Type = malicious
			}

			metricsRunAll(repo, filter)

			if len(*captured) != metricsQueryCount {
				t.Fatalf("captured %d queries, want %d", len(*captured), metricsQueryCount)
			}
			for _, query := range *captured {
				if strings.Contains(query.sql, "@") {
					t.Errorf("unbound named parameter in:\n%s", query.sql)
				}
				if strings.Contains(query.sql, "DROP TABLE") {
					t.Errorf("filter value interpolated into SQL:\n%s", query.sql)
				}

				highest := 0
				for _, match := range placeholder.FindAllStringSubmatch(query.sql, -1) {
					n, _ := strconv.Atoi(match[1])
					highest = max(highest, n)
				}
				if highest != len(query.vars) {
					t.Errorf("SQL uses $%d but binds %d values:\n%s", highest, len(query.vars), query.sql)
				}
			}
		})
	}
}
