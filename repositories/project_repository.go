package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/cactus-platform/cmaestro-core/storage/sql"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ErrRepositoryNameTaken is returned when another project already has the name.
var ErrRepositoryNameTaken = errors.New("repository name already taken")

// ProjectRepository manages the lifecycle of a project and everything it owns.
type ProjectRepository interface {
	// NameTaken reports whether a project other than except uses name.
	NameTaken(ctx context.Context, name string, except uuid.UUID) (bool, error)
	// Rename changes the name of a project. Everything else refers to its id.
	Rename(ctx context.Context, id uuid.UUID, name string) error
	// ListAliases returns the environments, tags and previews of a project, by name.
	ListAliases(ctx context.Context, projectID uuid.UUID) ([]models.CatalogAlias, error)
	// Delete removes a project and every record that belongs to it, in one
	// transaction. Tokens restricted to the project are revoked, not removed.
	Delete(ctx context.Context, id uuid.UUID) error
}

type ProjectRepositoryImpl struct {
	db *sql.Client
}

func NewProjectRepository(sqlDb *sql.Client) ProjectRepository {
	return &ProjectRepositoryImpl{db: sqlDb}
}

func (r *ProjectRepositoryImpl) NameTaken(ctx context.Context, name string, except uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Repository{}).Where("name = ? AND id <> ?", name, except).Count(&count).Error
	return count > 0, err
}

func (r *ProjectRepositoryImpl) Rename(ctx context.Context, id uuid.UUID, name string) error {
	res := r.db.WithContext(ctx).Model(&models.Repository{}).Where("id = ?", id).
		Updates(map[string]any{"name": name, "updated_at": time.Now()})
	if res.Error != nil {
		// 23505 is the unique violation: another request took the name meanwhile.
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) || strings.Contains(res.Error.Error(), "23505") {
			return ErrRepositoryNameTaken
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRepositoryNotFound
	}
	return nil
}

func (r *ProjectRepositoryImpl) ListAliases(ctx context.Context, projectID uuid.UUID) ([]models.CatalogAlias, error) {
	var out []models.CatalogAlias
	return out, r.db.WithContext(ctx).Where("project_id = ?", projectID).Order("name").Find(&out).Error
}

func (r *ProjectRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Versions hang off functions, so they go first.
		functions := tx.Model(&models.CatalogFunction{}).Select("id").Where("project_id = ?", id)
		if err := tx.Where("function_id IN (?)", functions).Delete(&models.CatalogFunctionVersion{}).Error; err != nil {
			return err
		}
		for _, owned := range []struct {
			model any
			query string
			arg   any
		}{
			{&models.CatalogAlias{}, "project_id = ?", id},
			{&models.CatalogRelease{}, "project_id = ?", id},
			{&models.CatalogFunction{}, "project_id = ?", id},
			{&models.Change{}, "project_id = ?", id},
			// image repositories are named <registry>/<project id>/<function>
			{&models.FunctionBuild{}, "repository LIKE ?", "%/" + id.String() + "/%"},
			{&models.ProjectBinding{}, "repository_id = ?", id},
			{&models.Artifact{}, "repository_id = ?", id},
		} {
			if err := tx.Where(owned.query, owned.arg).Delete(owned.model).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&models.APIToken{}).Where("project_id = ? AND revoked_at IS NULL", id).
			Update("revoked_at", time.Now()).Error; err != nil {
			return err
		}
		res := tx.Where("id = ?", id).Delete(&models.Repository{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrRepositoryNotFound
		}
		return nil
	})
}
