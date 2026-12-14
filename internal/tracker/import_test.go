package tracker

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestImportReportsDuplicatesAndDatabaseErrors(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m := &manager{db: lazy.New(func() (*gorm.DB, error) { return db, nil })}
	url := "udp://tracker.example:1234/announce"
	mock.ExpectExec("insert into trackers").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("insert into trackers").WillReturnResult(sqlmock.NewResult(0, 0))
	added, skipped, err := m.Import([]string{url, url, "bad-url"}, "")
	if err != nil || added != 1 || skipped != 2 {
		t.Fatalf("got added=%d skipped=%d err=%v", added, skipped, err)
	}
	want := errors.New("database unavailable")
	mock.ExpectExec("insert into trackers").WillReturnError(want)
	_, _, err = m.Import([]string{url}, "")
	if !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
