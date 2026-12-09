package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hiroshiyoka/orpheus/internal/storage"
)

func TestProjectsUseUUID(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "orpheus.db"), filepath.Join("..", "..", "migrations", "0001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NewRouter(db, "")
	do := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}

	rec := do(http.MethodPost, "/api/projects", `{"name":"a","url":"https://a.example.com"}`)
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if _, err := uuid.Parse(created.ID); err != nil {
		t.Fatalf("POST id %q is not a uuid", created.ID)
	}

	for _, path := range []string{"/api/projects/" + created.ID + "/checks", "/api/projects/" + created.ID + "/metrics"} {
		if rec := do(http.MethodGet, path, ""); rec.Code != http.StatusOK {
			t.Fatalf("%s: got %d", path, rec.Code)
		}
	}
	if rec := do(http.MethodPatch, "/api/projects/"+created.ID, `{"name":"b"}`); rec.Code != http.StatusOK {
		t.Fatalf("patch: got %d", rec.Code)
	}
	if rec := do(http.MethodGet, "/api/projects/"+uuid.NewString()+"/checks", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown uuid: got %d", rec.Code)
	}
	if rec := do(http.MethodGet, "/api/projects/1/checks", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("integer id must be rejected, got %d", rec.Code)
	}
}
