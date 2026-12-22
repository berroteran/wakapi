// Package reports provides the administrative reporting catalog for Wakapi.
package reports

import (
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed catalog.json
var catalog []byte

//go:embed activity.sql
var activitySQL string

type Panel struct {
	Title, Description, SQL string
	Activity, Series        bool
}
type Section struct {
	Slug, Title string
	Panels      []Panel
}
type Table struct {
	Columns   []string
	Rows      [][]string
	Truncated bool
}
type Store struct {
	pool     *pgxpool.Pool
	Sections []Section
}

func Enabled() bool { return os.Getenv("WAKAPI_REPORTS_DSN") != "" }
func Open(ctx context.Context) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(os.Getenv("WAKAPI_REPORTS_DSN"))
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 3
	cfg.MinConns = 0
	cfg.ConnConfig.ConnectTimeout = 4 * time.Second
	var sections []Section
	if err = json.Unmarshal(catalog, &sections); err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Store{pool, sections}, nil
}
func (s *Store) Close() { s.pool.Close() }
func (s *Store) Read(ctx context.Context, p Panel, args pgx.NamedArgs) (Table, error) {
	var table Table
	query := p.SQL
	if p.Activity {
		query = activitySQL + query
	}
	// The catalog is embedded and trusted. All filters are protocol parameters.
	rows, err := s.pool.Query(ctx, "SELECT * FROM ("+query+") AS report LIMIT 501", args, pgx.QueryResultFormats{pgx.TextFormatCode})
	if err != nil {
		return table, err
	}
	defer rows.Close()
	for _, f := range rows.FieldDescriptions() {
		table.Columns = append(table.Columns, f.Name)
	}
	for rows.Next() {
		if len(table.Rows) == 500 {
			table.Truncated = true
			break
		}
		record := make([]string, len(table.Columns))
		for i, b := range rows.RawValues() {
			if b == nil {
				record[i] = "—"
			} else {
				record[i] = string(b)
			}
		}
		table.Rows = append(table.Rows, record)
	}
	return table, rows.Err()
}

type Goal struct {
	Username, Name, Period, Project, Language, Since string
	Minutes                                          int
}

func (s *Store) SaveGoal(ctx context.Context, g Goal) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO goal(username,name,cadence,minutes,project,language,since)
        VALUES($1,$2,$3,$4,nullif($5,''),nullif($6,''),$7::text::date)
        ON CONFLICT(username,name) DO UPDATE SET cadence=excluded.cadence,minutes=excluded.minutes,
        project=excluded.project,language=excluded.language,since=excluded.since`,
		g.Username, g.Name, g.Period, g.Minutes, g.Project, g.Language, g.Since)
	return err
}
func (s *Store) SaveTeam(ctx context.Context, user, team string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO membership(username,team) VALUES($1,$2)
        ON CONFLICT(username) DO UPDATE SET team=excluded.team`, user, team)
	return err
}
