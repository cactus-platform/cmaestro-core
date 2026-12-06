package models

import (
	"time"

	"github.com/google/uuid"
)

// APIToken authorizes calls to the API. The secret is shown once at creation;
// only its SHA-256 is stored, so a database leak does not leak usable tokens.
type APIToken struct {
	ID       uuid.UUID `json:"id" gorm:"primaryKey"`
	TenantID uuid.UUID `json:"tenant_id" gorm:"index"`
	Name     string    `json:"name"`

	// Hash is the hex SHA-256 of the token secret.
	Hash string `json:"-" gorm:"uniqueIndex"`
	// Prefix is the first characters of the secret, to recognize a token in listings.
	Prefix string `json:"prefix"`

	// Scopes is a comma separated list: admin, deploy, logs, invoke.
	Scopes string `json:"scopes"`
	// ProjectID restricts the token to one project; the zero value means all.
	ProjectID uuid.UUID `json:"project_id"`

	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}
