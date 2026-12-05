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

var ErrChangeNotFound = errors.New("change not found")

type ChangeRepository interface {
	// FindChangeByHash returns the Change of a project with the given content hash.
	FindChangeByHash(ctx context.Context, projectID uuid.UUID, hash string) (*models.Change, error)
	// CreateChange stores a Change. A concurrent duplicate (same project and hash)
	// is ignored and the existing row is returned, so recording stays idempotent.
	CreateChange(ctx context.Context, change *models.Change) (*models.Change, error)
}

type ChangeRepositoryImpl struct {
	db *sql.Client
}

func NewChangeRepository(sqlDb *sql.Client) ChangeRepository {
	return &ChangeRepositoryImpl{db: sqlDb}
}

func (r *ChangeRepositoryImpl) FindChangeByHash(ctx context.Context, projectID uuid.UUID, hash string) (*models.Change, error) {
	var c models.Change
	err := r.db.WithContext(ctx).Where("project_id = ? AND hash = ?", projectID, hash).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrChangeNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ChangeRepositoryImpl) CreateChange(ctx context.Context, change *models.Change) (*models.Change, error) {
	if change == nil {
		return nil, errors.New("change cannot be nil")
	}
	res := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "project_id"}, {Name: "hash"}}, DoNothing: true}).
		Create(change)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 { // lost the race: return the winner
		return r.FindChangeByHash(ctx, change.ProjectID, change.Hash)
	}
	return change, nil
}
