package store

import (
	"path/filepath"
	"testing"
	"time"

	"volume_run/internal/model"
)

func TestReplaceWeek(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	act := func(id, name, week string, day int) model.Activity {
		return model.Activity{
			ID: id, Name: name, Sport: "running", TypeKey: "running", Week: week,
			StartedAt:  time.Date(2026, time.December, day, 8, 0, 0, 0, time.UTC),
			DistanceKm: 10, DurationS: 3600,
		}
	}
	if err := st.Upsert([]model.Activity{
		act("1", "Old name", "2026-W51", 14),
		act("2", "Deleted in Garmin", "2026-W51", 15),
		act("3", "Other week", "2026-W50", 7),
	}); err != nil {
		t.Fatal(err)
	}

	if err := st.ReplaceWeek("2026-W51", []model.Activity{act("1", "New name", "2026-W51", 14)}); err != nil {
		t.Fatal(err)
	}

	got, err := st.WeekActivities("2026-W51", "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "1" || got[0].Name != "New name" {
		t.Errorf("week 51 = %+v, want only activity 1 renamed to \"New name\"", got)
	}

	other, err := st.WeekActivities("2026-W50", "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 1 || other[0].ID != "3" {
		t.Errorf("week 50 = %+v, want activity 3 untouched", other)
	}
}
