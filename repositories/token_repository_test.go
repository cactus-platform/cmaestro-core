package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/google/uuid"
)

func TestTokenByHash(t *testing.T) {
	c, mock := newMockClient(t)
	id := uuid.New()
	mock.ExpectQuery(`SELECT \* FROM "api_tokens" WHERE hash = \$1`).WithArgs("abc", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "scopes"}).AddRow(id, "deploy,logs"))
	got, err := NewTokenRepository(c).TokenByHash(context.Background(), "abc")
	if err != nil || got.ID != id || got.Scopes != "deploy,logs" {
		t.Fatalf("%+v %v", got, err)
	}
	mock.ExpectQuery(`SELECT \* FROM "api_tokens"`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if _, err := NewTokenRepository(c).TokenByHash(context.Background(), "nope"); !errors.Is(err, ErrTokenNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestTokenWrites(t *testing.T) {
	c, mock := newMockClient(t)
	r := NewTokenRepository(c)
	ctx := context.Background()

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "api_tokens"`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.CreateToken(ctx, &models.APIToken{ID: uuid.New(), Hash: "h"}); err != nil {
		t.Fatal(err)
	}
	if r.CreateToken(ctx, nil) == nil {
		t.Fatal("nil must fail")
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "api_tokens" SET "revoked_at"=\$1 WHERE id = \$2 AND revoked_at IS NULL`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := r.RevokeToken(ctx, uuid.New(), time.Now()); err != nil {
		t.Fatal(err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "api_tokens" SET "last_used_at"=\$1 WHERE id = \$2`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := r.TouchToken(ctx, uuid.New(), time.Now()); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery(`SELECT \* FROM "api_tokens" ORDER BY created_at`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if l, err := r.ListTokens(ctx); err != nil || len(l) != 1 {
		t.Fatalf("%v %v", l, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
