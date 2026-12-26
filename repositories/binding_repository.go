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

var ErrBindingNotFound = errors.New("project binding not found")

type BindingRepository interface {
	// BindingByRemote finds the project bound to a provider repository.
	BindingByRemote(ctx context.Context, provider, owner, name string) (*models.ProjectBinding, error)
	// BindingByProject returns the binding of a project.
	BindingByProject(ctx context.Context, repositoryID uuid.UUID) (*models.ProjectBinding, error)
	// SaveBinding creates the binding of a project or replaces its remote.
	SaveBinding(ctx context.Context, binding *models.ProjectBinding) error
	// DeleteBinding removes the binding of a project, or answers ErrBindingNotFound.
	DeleteBinding(ctx context.Context, repositoryID uuid.UUID) error
}

type BindingRepositoryImpl struct {
	db *sql.Client
}

func NewBindingRepository(sqlDb *sql.Client) BindingRepository {
	return &BindingRepositoryImpl{db: sqlDb}
}

func (r *BindingRepositoryImpl) find(ctx context.Context, query string, args ...any) (*models.ProjectBinding, error) {
	var b models.ProjectBinding
	err := r.db.WithContext(ctx).Where(query, args...).Take(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrBindingNotFound
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BindingRepositoryImpl) BindingByRemote(ctx context.Context, provider, owner, name string) (*models.ProjectBinding, error) {
	return r.find(ctx, "provider = ? AND owner = ? AND name = ?", provider, owner, name)
}

func (r *BindingRepositoryImpl) BindingByProject(ctx context.Context, repositoryID uuid.UUID) (*models.ProjectBinding, error) {
	return r.find(ctx, "repository_id = ?", repositoryID)
}

func (r *BindingRepositoryImpl) SaveBinding(ctx context.Context, b *models.ProjectBinding) error {
	if b == nil {
		return errors.New("binding cannot be nil")
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "repository_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"provider", "owner", "name", "updated_at"}),
	}).Create(b).Error
}

func (r *BindingRepositoryImpl) DeleteBinding(ctx context.Context, repositoryID uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("repository_id = ?", repositoryID).Delete(&models.ProjectBinding{})
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrBindingNotFound
	}
	return res.Error
}
