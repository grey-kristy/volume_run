package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"volume_run/internal/garmin"
	"volume_run/internal/model"
	"volume_run/internal/store"
)

type syncResponse struct {
	Synced int    `json:"synced"`
	Error  string `json:"error,omitempty"`
}

func Sync(st *store.Store, gc *garmin.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		after, err := st.MaxStartedAt()
		if err != nil {
			log.Printf("sync: max started_at: %v", err)
		}

		activities, err := gc.ListActivities(after)
		if err != nil {
			log.Printf("sync: list activities: %v", err)
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(syncResponse{Error: err.Error()})
			return
		}

		if len(activities) > 0 {
			if err := st.Upsert(activities); err != nil {
				log.Printf("sync: upsert: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(syncResponse{Error: err.Error()})
				return
			}
		}

		json.NewEncoder(w).Encode(syncResponse{Synced: len(activities)})
	}
}

// SyncWeek re-downloads one ISO week from Garmin and replaces it in the store,
// so renamed or deleted workouts are updated: /api/sync-week?week=2026-W45
func SyncWeek(st *store.Store, gc *garmin.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fail := func(code int, err error) {
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(syncResponse{Error: err.Error()})
		}

		week := r.URL.Query().Get("week")
		monday, err := store.WeekStart(week)
		if err != nil {
			fail(http.StatusBadRequest, err)
			return
		}

		// Garmin lists newest first, so fetch everything since the week began and keep this week.
		all, err := gc.ListActivities(monday.Add(-time.Second))
		if err != nil {
			log.Printf("sync week %s: list activities: %v", week, err)
			fail(http.StatusBadGateway, err)
			return
		}
		var activities []model.Activity
		for _, a := range all {
			if a.Week == week {
				activities = append(activities, a)
			}
		}

		if err := st.ReplaceWeek(week, activities); err != nil {
			log.Printf("sync week %s: replace: %v", week, err)
			fail(http.StatusInternalServerError, err)
			return
		}
		json.NewEncoder(w).Encode(syncResponse{Synced: len(activities)})
	}
}
