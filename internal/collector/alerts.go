package collector

import (
	"database/sql"
	"log"
	"time"

	"github.com/hiroshiyoka/orpheus/internal/storage"
)

// A recovery older than this is stale news and is no longer retried.
const recoveryRetryWindow = 24 * time.Hour

// notifyIncident sends the alert for the project's latest incident of this type
// unless it is already logged, so a failed send is retried on the next call.
func notifyIncident(db *sql.DB, projectID int64, incidentType, openMessage, resolvedMessage, botToken, chatID string, send AlertSender) {
	if botToken == "" || chatID == "" {
		return
	}
	var id int64
	var resolvedAt sql.NullTime
	err := db.QueryRow(`SELECT id, resolved_at FROM incidents WHERE project_id = ? AND type = ? ORDER BY id DESC LIMIT 1`, projectID, incidentType).Scan(&id, &resolvedAt)
	if err == sql.ErrNoRows {
		return
	}
	if err != nil {
		log.Printf("alert incident lookup failed: %v", err)
		return
	}
	message := openMessage
	if resolvedAt.Valid {
		if time.Since(resolvedAt.Time) > recoveryRetryWindow {
			return
		}
		message = resolvedMessage
	}
	sent, err := storage.AlertSent(db, id, "telegram", message)
	if err != nil {
		log.Printf("alert lookup failed: %v", err)
		return
	}
	if sent {
		return
	}
	if err := send(botToken, chatID, message); err != nil {
		log.Printf("telegram alert failed: %v", err)
	} else if err := storage.InsertAlert(db, id, "telegram", message); err != nil {
		log.Printf("alert log failed: %v", err)
	}
}
