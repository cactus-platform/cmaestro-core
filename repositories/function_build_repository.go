package repositories

import (
	"context"
	"errors"

	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/cactus-platform/cmaestro-core/storage/sql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrFunctionBuildNotFound = errors.New("function build not found")

type FunctionBuildRepository interface {
	FindFunctionBuild(ctx context.Context, repository, hash string) (*models.FunctionBuild, error)
	// SaveFunctionBuild upserts: the first digest recorded for a hash wins.
	SaveFunctionBuild(ctx context.Context, build *models.FunctionBuild) error
}

type FunctionBuildRepositoryImpl struct {
	db *sql.Client
}

func NewFunctionBuildRepository(sqlDb *sql.Client) FunctionBuildRepository {
	return &FunctionBuildRepositoryImpl{db: sqlDb}
}

func (r *FunctionBuildRepositoryImpl) FindFunctionBuild(ctx context.Context, repository, hash string) (*models.FunctionBuild, error) {
	var b models.FunctionBuild
	err := r.db.WithContext(ctx).Where("repository = ? AND hash = ?", repository, hash).Take(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrFunctionBuildNotFound
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *FunctionBuildRepositoryImpl) SaveFunctionBuild(ctx context.Context, build *models.FunctionBuild) error {
	if build == nil {
		return errors.New("function build cannot be nil")
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "repository"}, {Name: "hash"}}, DoNothing: true}).
		Create(build).Error
}
