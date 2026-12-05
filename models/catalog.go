package models

import (
	"time"

	"github.com/google/uuid"
)

// CatalogFunction is the stable identity of a function. Its name can change.
type CatalogFunction struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey"`
	TenantID  uuid.UUID `json:"tenant_id" gorm:"index"`
	ProjectID uuid.UUID `json:"project_id" gorm:"uniqueIndex:idx_catalog_function_name"`
	Region    string    `json:"region"`
	Name      string    `json:"name" gorm:"uniqueIndex:idx_catalog_function_name"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CatalogFunctionVersion is one immutable build of a function.
type CatalogFunctionVersion struct {
	ID         uuid.UUID `json:"id" gorm:"primaryKey"`
	TenantID   uuid.UUID `json:"tenant_id"`
	Region     string    `json:"region"`
	FunctionID uuid.UUID `json:"function_id" gorm:"uniqueIndex:idx_catalog_version_hash"`
	ChangeID   uuid.UUID `json:"change_id"`

	ContentHash string `json:"content_hash" gorm:"uniqueIndex:idx_catalog_version_hash"`
	Image       string `json:"image"`
	Digest      string `json:"digest"`
	Spec        string `json:"spec" gorm:"type:text"` // language-neutral spec as JSON

	CreatedAt time.Time `json:"created_at"`
}

// CatalogRelease is the immutable set of versions produced by one Change.
type CatalogRelease struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey"`
	TenantID  uuid.UUID `json:"tenant_id"`
	ProjectID uuid.UUID `json:"project_id" gorm:"index"`
	Region    string    `json:"region"`
	ChangeID  uuid.UUID `json:"change_id"`

	VersionIDs string `json:"version_ids" gorm:"type:text"` // JSON array of uuids, order preserved

	// Env is the opaque JSON of the release's environment manifests (references
	// only, never secret values), keyed by environment name.
	Env string `json:"env" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at"`
}

// CatalogAlias points a name (environment, tag, preview) at a release.
type CatalogAlias struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey"`
	TenantID  uuid.UUID `json:"tenant_id"`
	ProjectID uuid.UUID `json:"project_id" gorm:"uniqueIndex:idx_catalog_alias_name"`
	Region    string    `json:"region"`
	Name      string    `json:"name" gorm:"uniqueIndex:idx_catalog_alias_name"`

	Kind      string     `json:"kind"`
	ReleaseID uuid.UUID  `json:"release_id"`
	ExpiresAt *time.Time `json:"expires_at"`

	UpdatedAt time.Time `json:"updated_at"`
}
