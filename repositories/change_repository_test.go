package repositories

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/cactus-platform/cmaestro-core/storage/sql"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newMockClient(t *testing.T) (*sql.Client, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g, err := gorm.Open(postgres.New(postgres.Config{Conn: db, PreferSimpleProtocol: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return &sql.Client{DB: g}, mock
}

func TestFindChangeByHashNotFound(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "changes" WHERE project_id = $1 AND hash = $2 LIMIT $3`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	_, err := NewChangeRepository(c).FindChangeByHash(context.Background(), uuid.New(), "h")
	if !errors.Is(err, ErrChangeNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestFindChangeByHashFound(t *testing.T) {
	c, mock := newMockClient(t)
	id := uuid.New()
	mock.ExpectQuery(`SELECT \* FROM "changes"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "hash"}).AddRow(id, "h"))
	got, err := NewChangeRepository(c).FindChangeByHash(context.Background(), uuid.New(), "h")
	if err != nil || got.ID != id {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestCreateChangeRejectsNil(t *testing.T) {
	c, _ := newMockClient(t)
	if _, err := NewChangeRepository(c).CreateChange(context.Background(), nil); err == nil {
		t.Fatal("nil must fail")
	}
}

func TestCreateChangeInserts(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "changes".*ON CONFLICT \("project_id","hash"\) DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	in := &models.Change{ID: uuid.New(), ProjectID: uuid.New(), Hash: "h"}
	got, err := NewChangeRepository(c).CreateChange(context.Background(), in)
	if err != nil || got != in {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateChangeReturnsWinnerOnConflict(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "changes"`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	winner := uuid.New()
	mock.ExpectQuery(`SELECT \* FROM "changes"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "hash"}).AddRow(winner, "h"))
	got, err := NewChangeRepository(c).CreateChange(context.Background(), &models.Change{ID: uuid.New(), ProjectID: uuid.New(), Hash: "h"})
	if err != nil || got.ID != winner {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestFunctionBuildRepository(t *testing.T) {
	c, mock := newMockClient(t)
	r := NewFunctionBuildRepository(c)

	mock.ExpectQuery(`SELECT \* FROM "function_builds"`).WillReturnRows(sqlmock.NewRows([]string{"repository"}))
	if _, err := r.FindFunctionBuild(context.Background(), "repo", "h"); !errors.Is(err, ErrFunctionBuildNotFound) {
		t.Fatalf("err = %v", err)
	}

	mock.ExpectQuery(`SELECT \* FROM "function_builds"`).
		WillReturnRows(sqlmock.NewRows([]string{"repository", "hash", "digest"}).AddRow("repo", "h", "sha256:x"))
	b, err := r.FindFunctionBuild(context.Background(), "repo", "h")
	if err != nil || b.Digest != "sha256:x" {
		t.Fatalf("got %+v, %v", b, err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "function_builds".*ON CONFLICT \("repository","hash"\) DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.SaveFunctionBuild(context.Background(), &models.FunctionBuild{Repository: "repo", Hash: "h", Digest: "d"}); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveFunctionBuild(context.Background(), nil); err == nil {
		t.Fatal("nil must fail")
	}
}
