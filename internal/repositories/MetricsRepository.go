package repositories

import (
	"fmt"
	"strings"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"gorm.io/gorm"
)

type MetricsRepository interface {
	Overview(filter models.MetricsFilter) (*models.MetricsOverview, error)
	Series(filter models.MetricsFilter) ([]models.MetricsPoint, error)
	Goals(filter models.MetricsFilter) ([]models.MetricsGoal, error)
	Places(filter models.MetricsFilter) ([]models.MetricsPlace, error)
	Types(filter models.MetricsFilter) ([]models.MetricsType, error)
}

type metricsRepository struct {
	DB *gorm.DB
}

func NewMetricsRepo(db *gorm.DB) MetricsRepository {
	return &metricsRepository{DB: db}
}

// Queries are assembled only from the constant fragments below; filter values are always bound by
// name through metricsParams. Every @name is wrapped in parentheses so GORM ends the name there.

const metricsActiveInitiative = "i.suspended_at IS NULL"

func metricsParams(filter models.MetricsFilter) map[string]any {
	params := map[string]any{
		"state":    filter.State,
		"city":     filter.City,
		"ods":      filter.ODS,
		"type":     filter.Type,
		"interval": filter.Interval,
	}
	if filter.From != nil {
		params["from"] = *filter.From
	}
	if filter.To != nil {
		params["to"] = filter.To.AddDate(0, 0, 1)
	}
	return params
}

// raw binds the params only when the query names one: GORM appends unused values as extra arguments.
func (r *metricsRepository) raw(query string, filter models.MetricsFilter) *gorm.DB {
	if strings.Contains(query, "@") {
		return r.DB.Raw(query, metricsParams(filter))
	}
	return r.DB.Raw(query)
}

func metricsScope(filter models.MetricsFilter) []string {
	var conditions []string
	if filter.State != "" {
		conditions = append(conditions, "(UPPER(TRIM(i.state)) = @state)")
	}
	if filter.City != "" {
		conditions = append(conditions, "(LOWER(TRIM(i.city)) = LOWER(@city))")
	}
	if filter.ODS != 0 {
		conditions = append(conditions, "(i.main_ods = @ods)")
	}
	if filter.Type != "" {
		conditions = append(conditions, "(TRIM(i.type) = @type)")
	}
	return conditions
}

func metricsPeriod(filter models.MetricsFilter) []string {
	var conditions []string
	if filter.From != nil {
		conditions = append(conditions, "(i.created_at >= @from)")
	}
	if filter.To != nil {
		conditions = append(conditions, "(i.created_at < @to)")
	}
	return conditions
}

func metricsAnd(groups ...[]string) string {
	var conditions []string
	for _, group := range groups {
		conditions = append(conditions, group...)
	}
	if len(conditions) == 0 {
		return "TRUE"
	}
	return strings.Join(conditions, " AND ")
}

func metricsActiveScope(filter models.MetricsFilter) string {
	return metricsAnd([]string{metricsActiveInitiative}, metricsScope(filter))
}

const metricsOverviewSQL = `
SELECT
	COUNT(*) AS total,
	COUNT(*) FILTER (WHERE i.suspended_at IS NULL) AS active,
	COUNT(*) FILTER (WHERE i.suspended_at IS NOT NULL) AS suspended,
	COUNT(*) FILTER (WHERE %s) AS new,
	CAST(COALESCE(SUM(i.impact) FILTER (WHERE i.suspended_at IS NULL), 0) AS bigint) AS people_served
FROM initiatives i
WHERE %s`

func (r *metricsRepository) Overview(filter models.MetricsFilter) (*models.MetricsOverview, error) {
	query := fmt.Sprintf(metricsOverviewSQL,
		metricsAnd([]string{metricsActiveInitiative}, metricsPeriod(filter)),
		metricsAnd(metricsScope(filter)),
	)

	var overview models.MetricsOverview
	if err := r.raw(query, filter).Scan(&overview).Error; err != nil {
		return nil, err
	}
	return &overview, nil
}

const metricsSeriesSQL = `
SELECT
	to_char(date_trunc(@interval, i.created_at AT TIME ZONE 'America/Sao_Paulo'), 'YYYY-MM-DD') AS date,
	COUNT(*) AS value
FROM initiatives i
WHERE %s
GROUP BY 1
ORDER BY 1`

// Series returns only the non-empty buckets of new initiatives, ordered by date.
func (r *metricsRepository) Series(filter models.MetricsFilter) ([]models.MetricsPoint, error) {
	query := fmt.Sprintf(metricsSeriesSQL,
		metricsAnd([]string{metricsActiveInitiative}, metricsScope(filter), metricsPeriod(filter)),
	)

	points := []models.MetricsPoint{}
	err := r.raw(query, filter).Scan(&points).Error
	return points, err
}

const metricsGoalsSQL = `
SELECT i.main_ods AS ods_number, COUNT(*) AS initiatives,
	CAST(COALESCE(SUM(i.impact), 0) AS bigint) AS people_served
FROM initiatives i
WHERE i.main_ods IS NOT NULL AND %s
GROUP BY i.main_ods`

// Goals returns only the goals with initiatives.
func (r *metricsRepository) Goals(filter models.MetricsFilter) ([]models.MetricsGoal, error) {
	goals := []models.MetricsGoal{}
	err := r.raw(fmt.Sprintf(metricsGoalsSQL, metricsActiveScope(filter)), filter).Scan(&goals).Error
	return goals, err
}

const metricsPlacesSQL = `
SELECT COALESCE(UPPER(TRIM(i.state)), '') AS state, COALESCE(TRIM(i.city), '') AS city, COUNT(*) AS count
FROM initiatives i
WHERE %s
GROUP BY 1, 2`

func (r *metricsRepository) Places(filter models.MetricsFilter) ([]models.MetricsPlace, error) {
	places := []models.MetricsPlace{}
	err := r.raw(fmt.Sprintf(metricsPlacesSQL, metricsActiveScope(filter)), filter).Scan(&places).Error
	return places, err
}

const metricsTypesSQL = `
SELECT
	COALESCE(TRIM(i.type), '') AS type,
	COUNT(*) AS initiatives,
	CAST(COALESCE(SUM(i.impact), 0) AS bigint) AS people_served
FROM initiatives i
WHERE %s
GROUP BY 1
ORDER BY 2 DESC, 1`

func (r *metricsRepository) Types(filter models.MetricsFilter) ([]models.MetricsType, error) {
	types := []models.MetricsType{}
	err := r.raw(fmt.Sprintf(metricsTypesSQL, metricsActiveScope(filter)), filter).Scan(&types).Error
	return types, err
}
