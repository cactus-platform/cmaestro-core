package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cactus-platform/cmaestro-core/models"
	"github.com/google/uuid"
)

func TestCatalogLookupsMapNotFound(t *testing.T) {
	c, mock := newMockClient(t)
	r := NewCatalogRepository(c)
	for _, table := range []string{"catalog_functions", "catalog_functions", "catalog_function_versions", "catalog_function_versions", "catalog_releases", "catalog_aliases"} {
		mock.ExpectQuery(`SELECT \* FROM "` + table + `"`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	}
	ctx := context.Background()
	p, id := uuid.New(), uuid.New()
	checks := []error{
		func() error { _, e := r.FunctionByName(ctx, p, "f"); return e }(),
		func() error { _, e := r.FunctionByID(ctx, p, id); return e }(),
		func() error { _, e := r.VersionByHash(ctx, id, "h"); return e }(),
		func() error { _, e := r.VersionByID(ctx, id); return e }(),
		func() error { _, e := r.GetRelease(ctx, id); return e }(),
		func() error { _, e := r.GetAlias(ctx, p, "prod"); return e }(),
	}
	for i, err := range checks {
		if !errors.Is(err, ErrCatalogNotFound) {
			t.Errorf("check %d: err = %v", i, err)
		}
	}
}

func TestCatalogFunctionFound(t *testing.T) {
	c, mock := newMockClient(t)
	id := uuid.New()
	mock.ExpectQuery(`SELECT \* FROM "catalog_functions"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(id, "Orders.create"))
	f, err := NewCatalogRepository(c).FunctionByName(context.Background(), uuid.New(), "Orders.create")
	if err != nil || f.ID != id || f.Name != "Orders.create" {
		t.Fatalf("got %+v, %v", f, err)
	}
}

func TestCatalogWritesUseUpserts(t *testing.T) {
	c, mock := newMockClient(t)
	r := NewCatalogRepository(c)
	ctx := context.Background()

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "catalog_functions".*ON CONFLICT \("id"\) DO UPDATE SET "name"`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.SaveFunction(ctx, &models.CatalogFunction{ID: uuid.New(), Name: "x"}); err != nil {
		t.Fatal(err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "catalog_function_versions".*ON CONFLICT DO NOTHING`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.SaveVersion(ctx, &models.CatalogFunctionVersion{ID: uuid.New()}); err != nil {
		t.Fatal(err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "catalog_aliases".*ON CONFLICT \("project_id","name"\) DO UPDATE SET "release_id"`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.SaveAlias(ctx, &models.CatalogAlias{ID: uuid.New(), Name: "prod"}); err != nil {
		t.Fatal(err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "catalog_aliases" WHERE project_id = \$1 AND name = \$2`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	if err := r.DeleteAlias(ctx, uuid.New(), "gone"); err != nil {
		t.Fatalf("deleting a missing alias is not an error: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "catalog_releases".*"env"`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.SaveRelease(ctx, &models.CatalogRelease{ID: uuid.New()}); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{r.SaveFunction(ctx, nil), r.SaveVersion(ctx, nil), r.SaveRelease(ctx, nil), r.SaveAlias(ctx, nil)} {
		if err == nil {
			t.Fatal("nil input must fail")
		}
	}
}
