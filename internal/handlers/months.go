package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"

	"volume_run/internal/store"
)

func Months(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sport := r.URL.Query().Get("sport")
		rows, err := st.MonthlySummary(sport)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if rows == nil {
			rows = []store.MonthRow{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rows)
	}
}

var monthRe = regexp.MustCompile(`^\d{4}-\d{2}$`)

// Month returns the per-sport breakdown for one month: /api/month?month=2026-11
func Month(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		month := r.URL.Query().Get("month")
		if !monthRe.MatchString(month) {
			http.Error(w, "month must look like 2026-11", http.StatusBadRequest)
			return
		}
		rows, err := st.MonthSports(month)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if rows == nil {
			rows = []store.SportRow{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rows)
	}
}
