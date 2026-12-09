package storage

import (
	"path/filepath"
	"testing"
)

func TestOpenRunsMigration(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "orpheus.db"), filepath.Join("..", "..", "migrations", "0001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, table := range []string{"projects", "checks", "metrics", "incidents", "alerts_sent"} {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("table %q was not created", table)
		}
	}
}

func TestRollbackUndoesLatestMigration(t *testing.T) {
	migrations := filepath.Join("..", "..", "migrations")
	db, err := Open(filepath.Join(t.TempDir(), "orpheus.db"), migrations)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	name, err := Rollback(db, migrations)
	if err != nil {
		t.Fatal(err)
	}
	if name != "0004_project_uuid.sql" {
		t.Fatalf("rolled back %q, want 0004_project_uuid.sql", name)
	}
	if _, err := db.Exec(`SELECT uuid FROM projects`); err == nil {
		t.Fatal("uuid column should be gone after rollback")
	}
}

func TestRollbackWalksBackToEmptySchema(t *testing.T) {
	migrations := filepath.Join("..", "..", "migrations")
	db, err := Open(filepath.Join(t.TempDir(), "orpheus.db"), migrations)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := 0; i < 4; i++ {
		if _, err := Rollback(db, migrations); err != nil {
			t.Fatalf("rollback %d: %v", i+1, err)
		}
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'projects'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("projects table should be dropped")
	}
}
