package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// sqlmock pretends to be the database, so no Postgres is needed.
func TestSave(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectExec("INSERT INTO discounts").
		WithArgs(500.0, 10.0, 450.0).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := (Postgres{DB: db}).Save(context.Background(), Calculation{500, 10, 450}); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestLatest(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("SELECT price, percent, final").
		WillReturnRows(sqlmock.NewRows([]string{"price", "percent", "final"}).AddRow(500.0, 10.0, 450.0))

	list, err := Postgres{DB: db}.Latest(context.Background())
	if err != nil || len(list) != 1 || list[0].Final != 450 {
		t.Fatalf("list %v, err %v", list, err)
	}
}
