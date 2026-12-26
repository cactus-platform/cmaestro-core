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

func TestBindingByRemote(t *testing.T) {
	c, mock := newMockClient(t)
	id, repo := uuid.New(), uuid.New()
	mock.ExpectQuery(`SELECT \* FROM "project_bindings" WHERE provider = \$1 AND owner = \$2 AND name = \$3`).
		WithArgs("github", "acme", "shop", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "repository_id"}).AddRow(id, repo))
	got, err := NewBindingRepository(c).BindingByRemote(context.Background(), "github", "acme", "shop")
	if err != nil || got.ID != id || got.RepositoryID != repo {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestBindingNotFound(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectQuery(`SELECT \* FROM "project_bindings"`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if _, err := NewBindingRepository(c).BindingByProject(context.Background(), uuid.New()); !errors.Is(err, ErrBindingNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestSaveBindingUpserts(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "project_bindings".*ON CONFLICT \("repository_id"\) DO UPDATE`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	b := &models.ProjectBinding{ID: uuid.New(), RepositoryID: uuid.New(), Provider: "github", Owner: "acme", Name: "shop", UpdatedAt: time.Now()}
	if err := NewBindingRepository(c).SaveBinding(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	if err := NewBindingRepository(c).SaveBinding(context.Background(), nil); err == nil {
		t.Fatal("nil binding must fail")
	}
}

func TestDeleteBinding(t *testing.T) {
	c, mock := newMockClient(t)
	repo := uuid.New()
	for _, rows := range []int64{1, 0} {
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM "project_bindings" WHERE repository_id = \$1`).WithArgs(repo).WillReturnResult(sqlmock.NewResult(0, rows))
		mock.ExpectCommit()
	}
	b := NewBindingRepository(c)
	if err := b.DeleteBinding(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if err := b.DeleteBinding(context.Background(), repo); !errors.Is(err, ErrBindingNotFound) {
		t.Fatalf("err = %v", err)
	}
}
