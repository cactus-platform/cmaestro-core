package models

import (
	"time"

	"github.com/google/uuid"
)

// Change is an immutable snapshot of a project's code, from a ZIP upload or git.
// ID is the UUID part of the change CRN. A project never has two Changes with
// the same content Hash, which makes recording idempotent.
type Change struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey"`
	TenantID  uuid.UUID `json:"tenant_id" gorm:"index"`
	ProjectID uuid.UUID `json:"project_id" gorm:"uniqueIndex:idx_change_project_hash"`

	Kind string `json:"kind"` // zip | git
	Ref  string `json:"ref"`
	SHA  string `json:"sha"`

	Hash        string `json:"hash" gorm:"uniqueIndex:idx_change_project_hash"`
	Size        int64  `json:"size"`
	SnapshotKey string `json:"snapshot_key"`

	CreatedAt time.Time `json:"created_at"`
}

// FunctionBuild records the image digest produced for a repository and content
// hash, so the same content is never built twice.
type FunctionBuild struct {
	Repository string `json:"repository" gorm:"primaryKey"`
	Hash       string `json:"hash" gorm:"primaryKey"`
	Digest     string `json:"digest"`

	CreatedAt time.Time `json:"created_at"`
}
