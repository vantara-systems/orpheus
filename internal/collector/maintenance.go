package collector

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/hiroshiyoka/orpheus/internal/storage"
)

// StartHeartbeat pings url every interval so an external service can alert when Orpheus stops.
func StartHeartbeat(ctx context.Context, url string, interval time.Duration) {
	if url == "" {
		return
	}
	client := http.Client{Timeout: 10 * time.Second}
	beat := func() {
		resp, err := client.Get(url)
		if err != nil {
			log.Printf("heartbeat failed: %v", err)
			return
		}
		resp.Body.Close()
	}
	beat()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			beat()
		}
	}
}

// StartRetention deletes checks older than keep, once at start and then every interval.
func StartRetention(ctx context.Context, db *sql.DB, keep, interval time.Duration) {
	prune := func() {
		n, err := storage.DeleteChecksBefore(db, time.Now().UTC().Add(-keep))
		if err != nil {
			log.Printf("retention failed: %v", err)
		} else if n > 0 {
			log.Printf("retention: deleted %d old checks", n)
		}
	}
	prune()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			prune()
		}
	}
}
