package repositories

import (
	"strings"
	"time"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const moderatedColumns = `id, COALESCE(name, '') AS name, COALESCE(type, '') AS type,
	COALESCE(main_ods, 0) AS main_ods, COALESCE(acting_area, '') AS acting_area,
	COALESCE(address, '') AS address, COALESCE(cep, '') AS cep,
	NULLIF(city, '') AS city, NULLIF(state, '') AS state, COALESCE(impact, 0) AS impact,
	created_at, suspended_at, suspension_reason, COALESCE(owner::text, '') AS owner_id`

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ModerationRepository serves the admin service.
type ModerationRepository interface {
	List(filter models.ModerationFilter) (*models.ModerationPage, error)
	Names(ids []string) ([]models.InitiativeName, error)
	CountByOwner(ownerIDs []string) ([]models.OwnerCount, error)
	Moderate(id string, apply func(suspendedAt *time.Time) (*models.SuspensionRequest, error)) (*models.ModeratedInitiative, error)
}

type moderationRepository struct {
	DB *gorm.DB
}

func NewModerationRepo(db *gorm.DB) ModerationRepository {
	return &moderationRepository{DB: db}
}

func (r *moderationRepository) List(filter models.ModerationFilter) (*models.ModerationPage, error) {
	page := &models.ModerationPage{Items: []models.ModeratedInitiative{}}
	if err := r.filter(filter).Count(&page.Total).Error; err != nil {
		return nil, err
	}
	if int64(filter.Offset) >= page.Total {
		return page, nil
	}

	err := r.filter(filter).
		Select(moderatedColumns).
		Order("created_at DESC, id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&page.Items).Error
	if err != nil {
		return nil, err
	}
	return page, nil
}

func (r *moderationRepository) filter(filter models.ModerationFilter) *gorm.DB {
	query := r.DB.Table("initiatives")
	if filter.Query != "" {
		pattern := "%" + likeEscaper.Replace(filter.Query) + "%"
		// One array parameter: a list of ids could pass the limit of 65535 parameters.
		query = query.Where(
			"(name ILIKE ? OR acting_area ILIKE ? OR email_owner ILIKE ? OR owner = ANY(CAST(? AS uuid[])))",
			pattern, pattern, pattern, pq.StringArray(filter.OwnerIDs),
		)
	}
	if filter.MainODS != 0 {
		query = query.Where("main_ods = ?", filter.MainODS)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.State != "" {
		query = query.Where("state = ?", filter.State)
	}

	switch filter.Status {
	case models.StatusActive:
		return query.Where("suspended_at IS NULL")
	case models.StatusSuspended:
		return query.Where("suspended_at IS NOT NULL")
	default:
		return query
	}
}

func (r *moderationRepository) Names(ids []string) ([]models.InitiativeName, error) {
	names := []models.InitiativeName{}
	if len(ids) == 0 {
		return names, nil
	}
	err := r.DB.Table("initiatives").Select("id, COALESCE(name, '') AS name").Where("id IN ?", ids).Find(&names).Error
	return names, err
}

func (r *moderationRepository) CountByOwner(ownerIDs []string) ([]models.OwnerCount, error) {
	counts := []models.OwnerCount{}
	if len(ownerIDs) == 0 {
		return counts, nil
	}
	err := r.DB.Table("initiatives").
		Select("owner AS owner_id, COUNT(*) AS initiatives").
		Where("owner IN ?", ownerIDs).
		Group("owner").
		Find(&counts).Error
	return counts, err
}

// Moderate locks the initiative, stores the suspension apply returns, nil to lift it, and reads the
// initiative again in one transaction.
func (r *moderationRepository) Moderate(id string, apply func(suspendedAt *time.Time) (*models.SuspensionRequest, error)) (*models.ModeratedInitiative, error) {
	var initiative models.ModeratedInitiative

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		var current struct{ SuspendedAt *time.Time }
		err := tx.Table("initiatives").
			Select("suspended_at").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", id).
			Take(&current).Error
		if err != nil {
			return err
		}

		suspension, err := apply(current.SuspendedAt)
		if err != nil {
			return err
		}
		values := map[string]any{"suspended_at": nil, "suspension_reason": nil, "updated_at": time.Now()}
		if suspension != nil {
			values["suspended_at"], values["suspension_reason"] = suspension.SuspendedAt, suspension.Reason
		}
		if err := tx.Table("initiatives").Where("id = ?", id).Updates(values).Error; err != nil {
			return err
		}

		return tx.Table("initiatives").Select(moderatedColumns).Where("id = ?", id).Take(&initiative).Error
	})
	if err != nil {
		return nil, err
	}
	return &initiative, nil
}
