package repositories

import (
	"context"
	"errors"

	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/cactus-platform/cmaestro-core/storage/sql"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrCatalogNotFound = errors.New("catalog record not found")

type CatalogRepository interface {
	FunctionByName(ctx context.Context, projectID uuid.UUID, name string) (*models.CatalogFunction, error)
	FunctionByID(ctx context.Context, projectID, id uuid.UUID) (*models.CatalogFunction, error)
	// SaveFunction inserts or updates (rename) a function by id.
	SaveFunction(ctx context.Context, f *models.CatalogFunction) error

	VersionByHash(ctx context.Context, functionID uuid.UUID, hash string) (*models.CatalogFunctionVersion, error)
	// VersionByID loads one function version by its id.
	VersionByID(ctx context.Context, id uuid.UUID) (*models.CatalogFunctionVersion, error)
	// SaveVersion is idempotent per (function, content hash).
	SaveVersion(ctx context.Context, v *models.CatalogFunctionVersion) error

	SaveRelease(ctx context.Context, r *models.CatalogRelease) error
	GetRelease(ctx context.Context, id uuid.UUID) (*models.CatalogRelease, error)

	GetAlias(ctx context.Context, projectID uuid.UUID, name string) (*models.CatalogAlias, error)
	// SaveAlias inserts or moves an alias by (project, name).
	SaveAlias(ctx context.Context, a *models.CatalogAlias) error
	// DeleteAlias removes an alias by (project, name). Removing an alias that does
	// not exist is not an error, so retirement is idempotent.
	DeleteAlias(ctx context.Context, projectID uuid.UUID, name string) error
}

type CatalogRepositoryImpl struct {
	db *sql.Client
}

func NewCatalogRepository(sqlDb *sql.Client) CatalogRepository {
	return &CatalogRepositoryImpl{db: sqlDb}
}

func take[T any](db *gorm.DB, dest *T, query string, args ...any) (*T, error) {
	err := db.Where(query, args...).Take(dest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCatalogNotFound
	}
	if err != nil {
		return nil, err
	}
	return dest, nil
}

func (r *CatalogRepositoryImpl) FunctionByName(ctx context.Context, projectID uuid.UUID, name string) (*models.CatalogFunction, error) {
	return take(r.db.WithContext(ctx), &models.CatalogFunction{}, "project_id = ? AND name = ?", projectID, name)
}

func (r *CatalogRepositoryImpl) FunctionByID(ctx context.Context, projectID, id uuid.UUID) (*models.CatalogFunction, error) {
	return take(r.db.WithContext(ctx), &models.CatalogFunction{}, "project_id = ? AND id = ?", projectID, id)
}

func (r *CatalogRepositoryImpl) SaveFunction(ctx context.Context, f *models.CatalogFunction) error {
	if f == nil {
		return errors.New("function cannot be nil")
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "updated_at"}),
	}).Create(f).Error
}

func (r *CatalogRepositoryImpl) VersionByHash(ctx context.Context, functionID uuid.UUID, hash string) (*models.CatalogFunctionVersion, error) {
	return take(r.db.WithContext(ctx), &models.CatalogFunctionVersion{}, "function_id = ? AND content_hash = ?", functionID, hash)
}

func (r *CatalogRepositoryImpl) VersionByID(ctx context.Context, id uuid.UUID) (*models.CatalogFunctionVersion, error) {
	return take(r.db.WithContext(ctx), &models.CatalogFunctionVersion{}, "id = ?", id)
}

func (r *CatalogRepositoryImpl) SaveVersion(ctx context.Context, v *models.CatalogFunctionVersion) error {
	if v == nil {
		return errors.New("version cannot be nil")
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(v).Error
}

func (r *CatalogRepositoryImpl) SaveRelease(ctx context.Context, rel *models.CatalogRelease) error {
	if rel == nil {
		return errors.New("release cannot be nil")
	}
	return r.db.WithContext(ctx).Create(rel).Error
}

func (r *CatalogRepositoryImpl) GetRelease(ctx context.Context, id uuid.UUID) (*models.CatalogRelease, error) {
	return take(r.db.WithContext(ctx), &models.CatalogRelease{}, "id = ?", id)
}

func (r *CatalogRepositoryImpl) GetAlias(ctx context.Context, projectID uuid.UUID, name string) (*models.CatalogAlias, error) {
	return take(r.db.WithContext(ctx), &models.CatalogAlias{}, "project_id = ? AND name = ?", projectID, name)
}

func (r *CatalogRepositoryImpl) SaveAlias(ctx context.Context, a *models.CatalogAlias) error {
	if a == nil {
		return errors.New("alias cannot be nil")
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "project_id"}, {Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"release_id", "expires_at", "updated_at"}),
	}).Create(a).Error
}

func (r *CatalogRepositoryImpl) DeleteAlias(ctx context.Context, projectID uuid.UUID, name string) error {
	return r.db.WithContext(ctx).Where("project_id = ? AND name = ?", projectID, name).Delete(&models.CatalogAlias{}).Error
}
