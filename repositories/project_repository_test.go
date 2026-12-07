package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestProjectDeleteRemovesEverythingInOneTransaction(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectBegin()
	for _, table := range []string{"catalog_function_versions", "catalog_aliases", "catalog_releases", "catalog_functions", "changes", "function_builds", "project_bindings", "artifacts"} {
		mock.ExpectExec(`DELETE FROM "` + table + `"`).WillReturnResult(sqlmock.NewResult(0, 1))
	}
	mock.ExpectExec(`UPDATE "api_tokens" SET "revoked_at"`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM "repositories"`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := NewProjectRepository(c).Delete(context.Background(), uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProjectDeleteRollsBackOnFailure(t *testing.T) {
	c, mock := newMockClient(t)
	boom := errors.New("boom")
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "catalog_function_versions"`).WillReturnError(boom)
	mock.ExpectRollback()
	if err := NewProjectRepository(c).Delete(context.Background(), uuid.New()); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProjectRenameOfAMissingProject(t *testing.T) {
	c, mock := newMockClient(t)
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "repositories"`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	err := NewProjectRepository(c).Rename(context.Background(), uuid.New(), "x")
	if !errors.Is(err, ErrRepositoryNotFound) {
		t.Fatalf("err = %v", err)
	}
}
