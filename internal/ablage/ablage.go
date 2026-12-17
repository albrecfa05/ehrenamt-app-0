// Package ablage öffnet die Datenbank, hält ihr Schema aktuell und sichert sie.
package ablage

import (
	"database/sql"
	"embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrationen/*.sql
var migrationen embed.FS

// Oeffnen öffnet (oder erstellt) die Datenbank im Ordner und spielt fehlende Migrationen ein.
func Oeffnen(ordner string) (*sql.DB, error) {
	if err := os.MkdirAll(ordner, 0o750); err != nil {
		return nil, err
	}
	p := url.Values{"_pragma": {"foreign_keys(1)", "journal_mode(WAL)", "busy_timeout(5000)"}, "_txlock": {"immediate"}}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(ordner, "vereinxeins.sqlite"))+"?"+p.Encode())
	if err != nil {
		return nil, err
	}
	if err := migrieren(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrieren(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS migration (name TEXT PRIMARY KEY, zeitpunkt TEXT NOT NULL)`); err != nil {
		return err
	}
	dateien, err := migrationen.ReadDir("migrationen")
	if err != nil {
		return err
	}
	for _, d := range dateien { // ReadDir liefert sortiert: 001_, 002_, …
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM migration WHERE name = ?`, d.Name()).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		inhalt, err := migrationen.ReadFile("migrationen/" + d.Name())
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err = tx.Exec(string(inhalt)); err == nil {
			_, err = tx.Exec(`INSERT INTO migration VALUES (?, ?)`, d.Name(), time.Now().UTC().Format(time.RFC3339))
		}
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("Migration %s: %w", d.Name(), err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// Sichern legt höchstens eine Sicherung pro Tag an und behält die letzten anzahl.
func Sichern(db *sql.DB, ordner string, anzahl int) error {
	ziel := filepath.Join(ordner, "sicherungen")
	if err := os.MkdirAll(ziel, 0o750); err != nil {
		return err
	}
	datei := filepath.Join(ziel, time.Now().Format("2006-01-02")+".sqlite")
	if _, err := os.Stat(datei); err == nil {
		return nil
	}
	// Erst unter anderem Namen schreiben, damit nie eine halbe Sicherung als fertig gilt
	if err := os.Remove(datei + ".tmp"); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := db.Exec(`VACUUM INTO ?`, datei+".tmp"); err != nil {
		return err
	}
	if err := os.Rename(datei+".tmp", datei); err != nil {
		return err
	}
	eintraege, err := os.ReadDir(ziel)
	if err != nil {
		return err
	}
	var alle []string
	for _, e := range eintraege {
		if strings.HasSuffix(e.Name(), ".sqlite") {
			alle = append(alle, e.Name())
		}
	}
	sort.Strings(alle)
	for len(alle) > anzahl {
		if err := os.Remove(filepath.Join(ziel, alle[0])); err != nil {
			return err
		}
		alle = alle[1:]
	}
	return nil
}
