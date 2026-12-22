package reports

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"os"
	"testing"
	"time"
)

func TestCatalog(t *testing.T) {
	var sections []Section
	if err := json.Unmarshal(catalog, &sections); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, s := range sections {
		if seen[s.Slug] || s.Title == "" || len(s.Panels) == 0 {
			t.Fatalf("invalid section %q", s.Slug)
		}
		seen[s.Slug] = true
		for _, p := range s.Panels {
			if p.Title == "" || p.SQL == "" {
				t.Fatalf("invalid panel in %q", s.Slug)
			}
		}
	}
	for _, slug := range []string{"personal", "proyectos", "equipos", "metas", "ia", "git"} {
		if !seen[slug] {
			t.Errorf("missing %s", slug)
		}
	}
}

// Set WAKAPI_TEST_REPORTS_DSN to a reporting database initialized from contrib/reports.
func TestQueries(t *testing.T) {
	dsn := os.Getenv("WAKAPI_TEST_REPORTS_DSN")
	if dsn == "" {
		t.Skip("requires test reporting database")
	}
	t.Setenv("WAKAPI_REPORTS_DSN", dsn)
	ctx := context.Background()
	s, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now()
	for _, group := range s.Sections {
		for _, p := range group.Panels {
			t.Run(group.Slug+"/"+p.Title, func(t *testing.T) {
				_, err := s.Read(ctx, p, pgx.NamedArgs{"start_time": now.AddDate(0, 0, -7), "end_time": now, "persona": "", "proyecto": "", "equipo": ""})
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
