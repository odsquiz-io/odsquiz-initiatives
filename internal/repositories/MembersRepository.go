package repositories

import (
	"time"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"gorm.io/gorm"
)

// initiatives.id is text when created by AutoMigrate and uuid when created by the goose migrations, so
// joins with initiative_members compare both sides as text.
const memberInitiativeColumns = `i.id AS initiative_id, COALESCE(i.name, '') AS initiative_name,
	COALESCE(i.main_ods, 0) AS main_ods, COALESCE(i.city, '') AS city, COALESCE(i.state, '') AS state,
	i.logo_object`

type MembersRepository interface {
	FindUser(id string) (*models.MemberAccount, error)
	FindUserByEmail(email string) (*models.MemberAccount, error)
	CreateMember(member *models.InitiativeMember) error
	ReadMember(id string) (*models.InitiativeMember, error)
	ReadMemberByUser(initiativeID, userID string) (*models.InitiativeMember, error)
	IsActiveMember(initiativeID, userID string) (bool, error)
	CountActiveMembers(initiativeID string) (int64, error)
	ListMembers(initiativeID string, withPending bool) ([]models.Member, error)
	ListInvitations(userID string) ([]models.Invitation, error)
	ListMemberships(userID string) ([]models.Membership, error)
	AcceptMember(id string, respondedAt time.Time) error
	DeleteMember(id string) error
}

type membersRepository struct {
	DB       *gorm.DB
	Accounts *Accounts
}

type memberInitiativeRow struct {
	ID             string
	CreatedAt      time.Time
	RespondedAt    *time.Time
	InitiativeID   string
	InitiativeName string
	MainODS        int
	City           string
	State          string
	LogoObject     *string
	InviterID      string
}

func NewMembersRepo(db *gorm.DB, accounts *Accounts) MembersRepository {
	return &membersRepository{DB: db, Accounts: accounts}
}

func (r *membersRepository) FindUser(id string) (*models.MemberAccount, error) {
	return r.Accounts.find(id)
}

func (r *membersRepository) FindUserByEmail(email string) (*models.MemberAccount, error) {
	return r.Accounts.findByEmail(email)
}

func (r *membersRepository) CreateMember(member *models.InitiativeMember) error {
	return r.DB.Create(member).Error
}

func (r *membersRepository) ReadMember(id string) (*models.InitiativeMember, error) {
	var member models.InitiativeMember

	err := r.DB.Take(&member, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	return &member, nil
}

func (r *membersRepository) ReadMemberByUser(initiativeID, userID string) (*models.InitiativeMember, error) {
	var member models.InitiativeMember

	err := r.DB.Take(&member, "initiative_id = ? AND user_id = ?", initiativeID, userID).Error
	if err != nil {
		return nil, err
	}

	return &member, nil
}

// IsActiveMember reports whether the user accepted an invitation to the initiative.
func (r *membersRepository) IsActiveMember(initiativeID, userID string) (bool, error) {
	var count int64

	err := r.DB.Model(&models.InitiativeMember{}).
		Where("initiative_id = ? AND user_id = ? AND status = ?", initiativeID, userID, models.MemberStatusActive).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *membersRepository) CountActiveMembers(initiativeID string) (int64, error) {
	var count int64

	err := r.DB.Model(&models.InitiativeMember{}).
		Where("initiative_id = ? AND status = ?", initiativeID, models.MemberStatusActive).
		Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

// ListMembers leaves out the members whose account no longer exists.
func (r *membersRepository) ListMembers(initiativeID string, withPending bool) ([]models.Member, error) {
	query := r.DB.Where("initiative_id = ?", initiativeID)
	if !withPending {
		query = query.Where("status = ?", models.MemberStatusActive)
	}

	var rows []models.InitiativeMember
	if err := query.Order("created_at, id").Find(&rows).Error; err != nil {
		return nil, err
	}

	userIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		userIDs = append(userIDs, row.UserID)
	}
	people, err := r.Accounts.people(userIDs)
	if err != nil {
		return nil, err
	}

	members := make([]models.Member, 0, len(rows))
	for _, row := range rows {
		user, ok := people[row.UserID]
		if !ok {
			continue
		}
		members = append(members, models.Member{
			ID:          row.ID,
			Status:      row.Status,
			User:        user,
			CreatedAt:   row.CreatedAt,
			RespondedAt: row.RespondedAt,
		})
	}

	return members, nil
}

func (r *membersRepository) ListInvitations(userID string) ([]models.Invitation, error) {
	var rows []memberInitiativeRow

	err := r.memberInitiatives(userID, models.MemberStatusPending).
		Select("m.id, m.created_at, m.invited_by AS inviter_id, " + memberInitiativeColumns).
		Order("m.created_at DESC, m.id DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	inviterIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		inviterIDs = append(inviterIDs, row.InviterID)
	}
	people, err := r.Accounts.people(inviterIDs)
	if err != nil {
		return nil, err
	}

	invitations := make([]models.Invitation, 0, len(rows))
	for _, row := range rows {
		invitations = append(invitations, models.Invitation{
			ID:         row.ID,
			Initiative: row.summary(),
			InvitedBy:  models.MemberUser{ID: row.InviterID, Name: people[row.InviterID].Name},
			CreatedAt:  row.CreatedAt,
		})
	}

	return invitations, nil
}

func (r *membersRepository) ListMemberships(userID string) ([]models.Membership, error) {
	var rows []memberInitiativeRow

	err := r.memberInitiatives(userID, models.MemberStatusActive).
		Select("m.id, m.responded_at, " + memberInitiativeColumns).
		Order("m.responded_at DESC, m.id DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	memberships := make([]models.Membership, 0, len(rows))
	for _, row := range rows {
		memberships = append(memberships, models.Membership{
			MembershipID: row.ID,
			Initiative:   row.summary(),
			Since:        row.RespondedAt,
		})
	}

	return memberships, nil
}

// memberInitiatives selects the user's member rows whose initiative is not suspended.
func (r *membersRepository) memberInitiatives(userID, status string) *gorm.DB {
	return r.DB.Table("initiative_members AS m").
		Joins("JOIN initiatives AS i ON i.id::text = m.initiative_id::text").
		Where("m.user_id = ? AND m.status = ? AND i.suspended_at IS NULL", userID, status)
}

func (r *membersRepository) AcceptMember(id string, respondedAt time.Time) error {
	result := r.DB.Model(&models.InitiativeMember{}).
		Where("id = ? AND status = ?", id, models.MemberStatusPending).
		Updates(map[string]any{"status": models.MemberStatusActive, "responded_at": respondedAt})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *membersRepository) DeleteMember(id string) error {
	result := r.DB.Delete(&models.InitiativeMember{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (row memberInitiativeRow) summary() models.InitiativeSummary {
	return models.InitiativeSummary{
		ID:      row.InitiativeID,
		Name:    row.InitiativeName,
		MainODS: row.MainODS,
		City:    row.City,
		State:   row.State,
		LogoURL: models.LogoURL(row.InitiativeID, row.LogoObject),
	}
}
