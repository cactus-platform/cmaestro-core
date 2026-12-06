package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/cactus-platform/cmaestro-core/storage/sql"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrTokenNotFound = errors.New("token not found")

type TokenRepository interface {
	CreateToken(ctx context.Context, t *models.APIToken) error
	// TokenByHash finds a token by the SHA-256 of its secret. Revoked and expired
	// tokens are returned as they are: the caller decides.
	TokenByHash(ctx context.Context, hash string) (*models.APIToken, error)
	ListTokens(ctx context.Context) ([]models.APIToken, error)
	// RevokeToken marks a token revoked; revoking twice keeps the first time.
	RevokeToken(ctx context.Context, id uuid.UUID, at time.Time) error
	// TouchToken records the last use.
	TouchToken(ctx context.Context, id uuid.UUID, at time.Time) error
}

type TokenRepositoryImpl struct {
	db *sql.Client
}

func NewTokenRepository(sqlDb *sql.Client) TokenRepository {
	return &TokenRepositoryImpl{db: sqlDb}
}

func (r *TokenRepositoryImpl) CreateToken(ctx context.Context, t *models.APIToken) error {
	if t == nil {
		return errors.New("token cannot be nil")
	}
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *TokenRepositoryImpl) TokenByHash(ctx context.Context, hash string) (*models.APIToken, error) {
	var t models.APIToken
	err := r.db.WithContext(ctx).Where("hash = ?", hash).Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTokenNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TokenRepositoryImpl) ListTokens(ctx context.Context) ([]models.APIToken, error) {
	var out []models.APIToken
	return out, r.db.WithContext(ctx).Order("created_at").Find(&out).Error
}

func (r *TokenRepositoryImpl) RevokeToken(ctx context.Context, id uuid.UUID, at time.Time) error {
	res := r.db.WithContext(ctx).Model(&models.APIToken{}).Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", at)
	return res.Error
}

func (r *TokenRepositoryImpl) TouchToken(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.APIToken{}).Where("id = ?", id).Update("last_used_at", at).Error
}
