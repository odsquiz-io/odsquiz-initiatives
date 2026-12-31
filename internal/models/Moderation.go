package models

import "time"

const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

// ModeratedInitiative is an initiative as the admin console shows it; the admin service resolves the
// owner's name with the auth service.
type ModeratedInitiative struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Type             string     `json:"type"`
	MainODS          int        `gorm:"column:main_ods" json:"main_ods"`
	ActingArea       string     `json:"acting_area"`
	Address          string     `json:"address"`
	CEP              string     `gorm:"column:cep" json:"cep"`
	City             *string    `json:"city"`
	State            *string    `json:"state"`
	Impact           int64      `json:"impact"`
	CreatedAt        time.Time  `json:"created_at"`
	SuspendedAt      *time.Time `json:"suspended_at"`
	SuspensionReason *string    `json:"suspension_reason"`
	OwnerID          string     `json:"owner_id"`
}

// ModerationFilter lists the initiatives that match Query or belong to one of OwnerIDs, the accounts
// whose e-mail matches it.
type ModerationFilter struct {
	Query    string   `json:"query"`
	OwnerIDs []string `json:"owner_ids"`
	Status   string   `json:"status"`
	MainODS  int      `json:"main_ods"`
	Type     string   `json:"type"`
	State    string   `json:"state"`
	Limit    int      `json:"limit"`
	Offset   int      `json:"offset"`
}

type ModerationPage struct {
	Items []ModeratedInitiative `json:"items"`
	Total int64                 `json:"total"`
}

type SuspensionRequest struct {
	Reason      string    `json:"reason"`
	SuspendedAt time.Time `json:"suspended_at"`
}

type IDsRequest struct {
	IDs []string `json:"ids"`
}

type InitiativeName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type OwnerCount struct {
	OwnerID     string `json:"owner_id"`
	Initiatives int64  `json:"initiatives"`
}
