package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hiroshiyoka/orpheus/internal/storage"
)

func TestStartHeartbeat(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { StartHeartbeat(ctx, srv.URL, 20*time.Millisecond); close(done) }()
	time.Sleep(150 * time.Millisecond)
	cancel()
	<-done
	if hits.Load() < 2 {
		t.Fatalf("expected repeated heartbeats, got %d", hits.Load())
	}
}

func TestStartHeartbeatEmptyURLReturns(t *testing.T) {
	StartHeartbeat(context.Background(), "", time.Millisecond) // must not block
}

func TestStartRetentionDeletesOldChecks(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "orpheus.db"), filepath.Join("..", "..", "migrations", "0001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := storage.CreateProject(db, storage.Project{Name: "x", URL: "https://example.com", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, at := range []time.Time{now.Add(-48 * time.Hour), now.Add(-time.Hour)} {
		if _, err := storage.InsertCheck(db, storage.Check{ProjectID: p.ID, CheckedAt: at, IsUp: true}); err != nil {
			t.Fatal(err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	go StartRetention(ctx, db, 24*time.Hour, time.Hour)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		checks, _ := storage.GetChecksByProject(db, p.ID, time.Time{})
		if len(checks) == 1 {
			cancel()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	t.Fatal("old check was not deleted")
}
