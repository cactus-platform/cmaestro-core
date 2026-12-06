package models

import (
	"time"

	"github.com/google/uuid"
)

// ProjectBinding ties a project (repository) to a repository at a git provider.
// It holds no credential: the webhook secret lives in the secret store, under
// a path derived from the project.
type ProjectBinding struct {
	ID           uuid.UUID `json:"id" gorm:"primaryKey"`
	RepositoryID uuid.UUID `json:"repository_id" gorm:"uniqueIndex"`

	Provider string `json:"provider" gorm:"uniqueIndex:idx_binding_remote"` // github | gitlab
	Owner    string `json:"owner" gorm:"uniqueIndex:idx_binding_remote"`
	Name     string `json:"name" gorm:"uniqueIndex:idx_binding_remote"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
