package collector

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/hiroshiyoka/orpheus/internal/storage"
)

func TestNotifyIncidentRetriesUntilSent(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "orpheus.db"), filepath.Join("..", "..", "migrations", "0001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := storage.CreateProject(db, storage.Project{Name: "Example", URL: "https://example.com", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	incident, err := storage.CreateIncident(db, storage.Incident{ProjectID: p.ID, Type: "downtime", StartedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	fail := true
	send := func(_, _, message string) error {
		if fail {
			return errors.New("telegram down")
		}
		got = append(got, message)
		return nil
	}
	notify := func() { notifyIncident(db, p.ID, "downtime", "down", "recovered", "token", "chat", send) }

	notify() // fails
	fail = false
	notify() // retried
	notify() // already sent
	if err := storage.ResolveIncident(db, incident.ID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	fail = true
	notify() // fails
	fail = false
	notify()
	notify()
	if len(got) != 2 || got[0] != "down" || got[1] != "recovered" {
		t.Fatalf("sent = %q", got)
	}

	// Old recoveries are not replayed.
	if _, err := db.Exec(`DELETE FROM alerts_sent`); err != nil {
		t.Fatal(err)
	}
	if err := storage.ResolveIncident(db, incident.ID, time.Now().UTC().Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got = nil
	notify()
	if len(got) != 0 {
		t.Fatalf("stale alert sent: %q", got)
	}
}
