package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
)

func Open(path, migrationPath string) (*sql.DB, error) {
	if directory := filepath.Dir(path); directory != "." {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000`); err != nil {
		db.Close()
		return nil, err
	}
	dir := migrationDir(migrationPath)
	migrations, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		db.Close()
		return nil, err
	}
	migrations = slices.DeleteFunc(migrations, func(m string) bool { return strings.HasSuffix(m, ".down.sql") })
	sort.Strings(migrations)
	if len(migrations) == 0 {
		migrations = []string{migrationPath}
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at DATETIME DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		db.Close()
		return nil, err
	}
	for _, m := range migrations {
		name := filepath.Base(m)
		var applied int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, name).Scan(&applied); err != nil {
			db.Close()
			return nil, err
		}
		if applied > 0 {
			continue
		}
		data, err := os.ReadFile(m)
		if err != nil {
			db.Close()
			return nil, err
		}
		if _, err := db.Exec(string(data)); err != nil {
			// ponytail: tolerate re-running ADD COLUMN on DBs created before tracking existed
			if !strings.Contains(err.Error(), "duplicate column name") {
				db.Close()
				return nil, err
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations (name) VALUES (?)`, name); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func migrationDir(migrationPath string) string {
	if info, err := os.Stat(migrationPath); err == nil && !info.IsDir() {
		return filepath.Dir(migrationPath)
	}
	return migrationPath
}

// Rollback undoes the most recently applied migration using its NAME.down.sql file
// and returns the migration name.
func Rollback(db *sql.DB, migrationPath string) (string, error) {
	var name string
	if err := db.QueryRow(`SELECT name FROM schema_migrations ORDER BY name DESC LIMIT 1`).Scan(&name); err != nil {
		return "", err
	}
	downFile := filepath.Join(migrationDir(migrationPath), strings.TrimSuffix(name, ".sql")+".down.sql")
	data, err := os.ReadFile(downFile)
	if err != nil {
		return "", fmt.Errorf("no down migration for %s: %w", name, err)
	}
	if _, err := db.Exec(string(data)); err != nil {
		return "", fmt.Errorf("rollback %s: %w", name, err)
	}
	if _, err := db.Exec(`DELETE FROM schema_migrations WHERE name = ?`, name); err != nil {
		return "", err
	}
	return name, nil
}
