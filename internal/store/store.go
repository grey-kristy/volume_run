package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"volume_run/internal/model"
)

type Store struct {
	db *sql.DB
}

type WeekRow struct {
	Week  string  `json:"week"`
	Km    float64 `json:"km"`
	Hours float64 `json:"hours"`
}

type MonthRow struct {
	Month string  `json:"month"` // "2026-03"
	Km    float64 `json:"km"`
	Hours float64 `json:"hours"`
}

type ActivityRow struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	TypeKey    string  `json:"type_key"`   // raw Garmin sport, e.g. "trail_running"
	StartedAt  string  `json:"started_at"` // RFC3339 UTC
	DistanceKm float64 `json:"km"`
	DurationS  int     `json:"duration_s"`
	AverageHR  int     `json:"avg_hr"`
	MaxHR      int     `json:"max_hr"`
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS activities (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL DEFAULT '',
			sport       TEXT NOT NULL,
			type_key    TEXT NOT NULL DEFAULT '',
			started_at  TEXT NOT NULL,
			week        TEXT NOT NULL,
			distance_km REAL NOT NULL,
			duration_s  INTEGER NOT NULL,
			avg_hr      INTEGER NOT NULL DEFAULT 0,
			max_hr      INTEGER NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_week_sport ON activities(week, sport);	`)
	return err
}

func (s *Store) Upsert(activities []model.Activity) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO activities (id, name, sport, type_key, started_at, week, distance_km, duration_s, avg_hr, max_hr)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, a := range activities {
		_, err := stmt.Exec(a.ID, a.Name, a.Sport, a.TypeKey, a.StartedAt.UTC().Format(time.RFC3339), a.Week, a.DistanceKm, a.DurationS, a.AverageHR, a.MaxHR)
		if err != nil {
			return fmt.Errorf("upsert %s: %w", a.ID, err)
		}
	}
	return tx.Commit()
}

// MaxStartedAt returns the most recent activity start time, or zero time if the table is empty.
func (s *Store) MaxStartedAt() (time.Time, error) {
	var raw sql.NullString
	err := s.db.QueryRow(`SELECT MAX(started_at) FROM activities`).Scan(&raw)
	if err != nil || !raw.Valid {
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339, raw.String)
	return t, err
}

// WeeklySummary returns km and hours grouped by ISO week, newest first.
// sport must be "all", "running", "cycling", or "swimming".
func (s *Store) WeeklySummary(sport string) ([]WeekRow, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if sport == "" || sport == "all" {
		rows, err = s.db.Query(`
			SELECT week,
			       ROUND(SUM(distance_km), 2),
			       ROUND(SUM(duration_s) / 3600.0, 2)
			FROM   activities
			GROUP  BY week
			ORDER  BY week DESC
		`)
	} else {
		rows, err = s.db.Query(`
			SELECT week,
			       ROUND(SUM(distance_km), 2),
			       ROUND(SUM(duration_s) / 3600.0, 2)
			FROM   activities
			WHERE  sport = ?
			GROUP  BY week
			ORDER  BY week DESC
		`, sport)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []WeekRow
	for rows.Next() {
		var r WeekRow
		if err := rows.Scan(&r.Week, &r.Km, &r.Hours); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return fillEmptyWeeks(result, time.Now()), nil
}

// MonthlySummary returns km and hours grouped by calendar month ("2026-03"), newest first.
// The month is taken from the activity's local start time.
// sport must be "all", "running", "cycling", or "swimming".
func (s *Store) MonthlySummary(sport string) ([]MonthRow, error) {
	query := `
		SELECT substr(started_at, 1, 7) AS month,
		       ROUND(SUM(distance_km), 2),
		       ROUND(SUM(duration_s) / 3600.0, 2)
		FROM   activities
		%s
		GROUP  BY month
		ORDER  BY month DESC`
	var (
		rows *sql.Rows
		err  error
	)
	if sport == "" || sport == "all" {
		rows, err = s.db.Query(fmt.Sprintf(query, ""))
	} else {
		rows, err = s.db.Query(fmt.Sprintf(query, "WHERE sport = ?"), sport)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []MonthRow
	for rows.Next() {
		var r MonthRow
		if err := rows.Scan(&r.Month, &r.Km, &r.Hours); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

// fillEmptyWeeks inserts zero rows for weeks without workouts, from the oldest
// week in rows up to the week containing now. rows must be sorted newest first.
func fillEmptyWeeks(rows []WeekRow, now time.Time) []WeekRow {
	if len(rows) == 0 {
		return rows
	}
	byWeek := make(map[string]WeekRow, len(rows))
	for _, r := range rows {
		byWeek[r.Week] = r
	}

	oldest, err := weekStart(rows[len(rows)-1].Week)
	if err != nil {
		return rows
	}
	newest, err := weekStart(rows[0].Week)
	if err != nil {
		return rows
	}
	y, w := now.ISOWeek()
	if cur, err := weekStart(isoWeekLabel(y, w)); err == nil && cur.After(newest) {
		newest = cur
	}

	var out []WeekRow
	for d := newest; !d.Before(oldest); d = d.AddDate(0, 0, -7) {
		label := isoWeekLabel(d.ISOWeek())
		if r, ok := byWeek[label]; ok {
			out = append(out, r)
		} else {
			out = append(out, WeekRow{Week: label})
		}
	}
	return out
}

func isoWeekLabel(year, week int) string {
	return fmt.Sprintf("%04d-W%02d", year, week)
}

// weekStart returns the Monday (UTC midnight) of an ISO week label like "2026-W45".
func weekStart(label string) (time.Time, error) {
	var year, week int
	if _, err := fmt.Sscanf(label, "%d-W%d", &year, &week); err != nil {
		return time.Time{}, fmt.Errorf("bad week label %q: %w", label, err)
	}
	// January 4th is always in ISO week 1.
	jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
	monday := jan4.AddDate(0, 0, -((int(jan4.Weekday()) + 6) % 7))
	return monday.AddDate(0, 0, (week-1)*7), nil
}

// WeekActivities returns individual activities for a given ISO week, ordered by start time.
func (s *Store) WeekActivities(week, sport string) ([]ActivityRow, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if sport == "" || sport == "all" {
		rows, err = s.db.Query(`
			SELECT id, name, type_key, started_at, distance_km, duration_s, avg_hr, max_hr
			FROM   activities
			WHERE  week = ?
			ORDER  BY started_at
		`, week)
	} else {
		rows, err = s.db.Query(`
			SELECT id, name, type_key, started_at, distance_km, duration_s, avg_hr, max_hr
			FROM   activities
			WHERE  week = ? AND sport = ?
			ORDER  BY started_at
		`, week, sport)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ActivityRow
	for rows.Next() {
		var r ActivityRow
		if err := rows.Scan(&r.ID, &r.Name, &r.TypeKey, &r.StartedAt, &r.DistanceKm, &r.DurationS, &r.AverageHR, &r.MaxHR); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}
