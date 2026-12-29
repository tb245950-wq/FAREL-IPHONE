package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var storageName = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func main() {
	quarantine := flag.Bool("quarantine", false, "move unreferenced UUID objects into private quarantine; stop all API writers first")
	flag.Parse()
	dir, dsn := os.Getenv("EVIDENCE_DIR"), os.Getenv("APP_DATABASE_URL")
	if !filepath.IsAbs(dir) || dsn == "" {
		log.Fatal("EVIDENCE_DIR and APP_DATABASE_URL required")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		log.Fatal("database unavailable")
	}
	defer db.Close()
	rows, e := db.Query("SELECT storage_id FROM remediation_evidence WHERE storage_id IS NOT NULL")
	if e != nil {
		log.Fatal("evidence metadata unavailable")
	}
	known := map[string]bool{}
	for rows.Next() {
		var id string
		if rows.Scan(&id) != nil {
			log.Fatal("metadata read failed")
		}
		known[id] = true
	}
	if e = rows.Err(); e != nil {
		log.Fatal("metadata read failed")
	}
	rows.Close()
	entries, e := os.ReadDir(dir)
	if e != nil {
		log.Fatal("private evidence directory unavailable")
	}
	orphan := []string{}
	present := map[string]bool{}
	for _, entry := range entries {
		if !storageName.MatchString(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		present[entry.Name()] = true
		if !known[entry.Name()] {
			orphan = append(orphan, entry.Name())
		}
	}
	missing := 0
	for id := range known {
		if !present[id] {
			missing++
		}
	}
	if *quarantine && len(orphan) > 0 {
		q := filepath.Join(dir, "quarantine")
		if e = os.MkdirAll(q, 0700); e != nil {
			log.Fatal("quarantine unavailable")
		}
		for _, id := range orphan {
			if _, err := os.Lstat(filepath.Join(q, id)); err == nil || !os.IsNotExist(err) {
				log.Fatal("quarantine destination already exists or is unavailable")
			}
			if e = os.Rename(filepath.Join(dir, id), filepath.Join(q, id)); e != nil {
				log.Fatal("quarantine move failed")
			}
		}
	}
	fmt.Printf("referenced=%d orphan=%d missing=%d quarantined=%t\n", len(known), len(orphan), missing, *quarantine)
	if missing > 0 {
		os.Exit(1)
	}
}
