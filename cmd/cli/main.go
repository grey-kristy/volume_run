package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"volume_run/internal/garmin"
	"volume_run/internal/handlers"
	"volume_run/internal/store"
	"volume_run/static"
)

func main() {
	addr   := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", defaultDBPath(), "SQLite database path")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0755); err != nil {
		log.Fatalf("create db dir: %v", err)
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	gc := garmin.NewClient()

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(static.FS))
	mux.HandleFunc("/api/status", handlers.Status(gc))
	mux.HandleFunc("/api/key", handlers.SetKey(gc))
	mux.HandleFunc("/api/weeks", handlers.Weeks(st))
	mux.HandleFunc("/api/months", handlers.Months(st))
	mux.HandleFunc("/api/month", handlers.Month(st))
	mux.HandleFunc("/api/sync", handlers.Sync(st, gc))
	mux.HandleFunc("/api/sync-week", handlers.SyncWeek(st, gc))
	mux.HandleFunc("/api/activities", handlers.Activities(st))

	log.Printf("listening on %s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

// defaultDBPath returns $HOME/.vlrun/garmin.db where $HOME is set (macOS, Linux),
// and ./.vlrun/garmin.db otherwise (e.g. Windows).
func defaultDBPath() string {
	dir := ".vlrun"
	if home := os.Getenv("HOME"); home != "" {
		dir = filepath.Join(home, ".vlrun")
	}
	return filepath.Join(dir, "garmin.db")
}
