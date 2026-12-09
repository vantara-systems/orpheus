package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestProjectCRUD(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "orpheus.db"), filepath.Join("..", "..", "migrations", "0001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	zoneID := "zone-1"
	created, err := CreateProject(db, Project{
		Name:                 "Orpheus",
		URL:                  "https://example.com",
		CloudflareZoneID:     &zoneID,
		CheckIntervalSeconds: 30,
		IsActive:             true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.CreatedAt.IsZero() {
		t.Fatalf("created project has incomplete metadata: %+v", created)
	}

	got, err := GetProject(db, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != created.Name || got.URL != created.URL || got.CloudflareZoneID == nil || *got.CloudflareZoneID != zoneID {
		t.Fatalf("got project does not match created project: %+v", got)
	}

	got.Name = "Updated Orpheus"
	got.IsActive = false
	if err := UpdateProject(db, got); err != nil {
		t.Fatal(err)
	}
	updated, err := GetProject(db, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != got.Name || updated.IsActive != got.IsActive {
		t.Fatalf("project was not updated: %+v", updated)
	}

	projects, err := ListProjects(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].ID != created.ID {
		t.Fatalf("unexpected project list: %+v", projects)
	}
}

func TestMigrationBackfillsProjectUUID(t *testing.T) {
	migrations := t.TempDir()
	copyMigration := func(name string) {
		data, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(migrations, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"0001_init.sql", "0002_add_failure_threshold.sql", "0003_add_cloudflare_worker_identity.sql"} {
		copyMigration(name)
	}
	path := filepath.Join(t.TempDir(), "orpheus.db")
	db, err := Open(path, migrations)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old-1", "old-2"} {
		if _, err := db.Exec(`INSERT INTO projects (name, url) VALUES (?, 'https://old.example.com')`, name); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	copyMigration("0004_project_uuid.sql")
	db, err = Open(path, migrations)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	seen := map[string]bool{}
	rows, err := db.Query(`SELECT uuid FROM projects`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		if len(id) != 36 || id[14] != '4' || seen[id] {
			t.Fatalf("expected distinct v4 uuids, got %q", id)
		}
		seen[id] = true
	}
	if len(seen) != 2 {
		t.Fatalf("expected 2 uuids, got %d", len(seen))
	}
}

func TestGetProjectStatus(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "orpheus.db"), filepath.Join("..", "..", "migrations", "0001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := CreateProject(db, Project{Name: "s", URL: "https://s.example.com", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}

	empty, err := GetProjectStatus(db, p.ID, time.Now().UTC())
	if err != nil || empty.IsUp || empty.LastCheckedAt != nil || empty.Uptime24hPercent != 0 {
		t.Fatalf("no checks: %+v, %v", empty, err)
	}

	now := time.Now().UTC()
	rt := 120
	for _, c := range []Check{
		{ProjectID: p.ID, CheckedAt: now.Add(-48 * time.Hour), IsUp: false}, // outside the 24h window
		{ProjectID: p.ID, CheckedAt: now.Add(-3 * time.Hour), IsUp: false},
		{ProjectID: p.ID, CheckedAt: now.Add(-2 * time.Hour), IsUp: true},
		{ProjectID: p.ID, CheckedAt: now.Add(-1 * time.Hour), IsUp: true, ResponseTimeMS: &rt},
	} {
		if _, err := InsertCheck(db, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := GetProjectStatus(db, p.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsUp || got.ResponseTimeMS == nil || *got.ResponseTimeMS != 120 || got.LastCheckedAt == nil {
		t.Fatalf("latest check not reflected: %+v", got)
	}
	if got.Uptime24hPercent != 66.7 { // 2 of 3 checks inside the window
		t.Fatalf("uptime = %v, want 66.7", got.Uptime24hPercent)
	}
}
