// Package api enthält die Schnittstelle für die eigene Oberfläche und die Anmeldung.
package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"modernc.org/sqlite"
	sqlitelib "modernc.org/sqlite/lib"
)

// Optionen für den Server.
type Optionen struct {
	SicheresCookie   bool   // nur über HTTPS senden
	EinrichtungsCode string // wenn gesetzt, braucht die Ersteinrichtung diesen Code
}

type server struct {
	db     *sql.DB
	opt    Optionen
	bremse *bremse
}

// datenzugriff ist bei Lesezugriffen die Datenbank, bei Änderungen eine Transaktion.
type datenzugriff interface {
	Exec(string, ...any) (sql.Result, error)
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

// anfrage trägt alles, was eine Funktion über Konto, Verein und Daten wissen muss.
type anfrage struct {
	*http.Request
	w     http.ResponseWriter
	q     datenzugriff
	konto konto
	org   string
}

type fehler struct {
	status int
	text   string
}

func (f fehler) Error() string { return f.text }

func ungueltig(text string) error { return fehler{http.StatusBadRequest, text} }

var nichtGefunden = fehler{http.StatusNotFound, "Nicht gefunden."}

type funktion func(*anfrage) (any, error)

// Neu baut den Server. web ist die fertige Oberfläche.
func Neu(db *sql.DB, web fs.FS, opt Optionen) http.Handler {
	s := &server{db: db, opt: opt, bremse: neueBremse()}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/status", s.offen(s.status))
	mux.HandleFunc("POST /api/einrichten", s.offen(s.einrichten))
	mux.HandleFunc("POST /api/anmelden", s.offen(s.anmelden))
	mux.HandleFunc("POST /api/abmelden", s.angemeldet(s.abmelden))
	mux.HandleFunc("GET /api/ich", s.angemeldet(s.ich))
	mux.HandleFunc("POST /api/passwort", s.angemeldet(s.passwortAendern))

	// Alles Weitere gehört immer zu genau einem Verein
	mitarbeit := func(pfad string, f funktion) { mux.HandleFunc(imVerein(pfad), s.verein("", f)) }
	verwaltung := func(pfad string, f funktion) { mux.HandleFunc(imVerein(pfad), s.verein("verwaltung", f)) }

	mitarbeit("GET /uebersicht", uebersicht)
	mitarbeit("GET /personen", personen)
	mitarbeit("POST /personen", personAnlegen)
	mitarbeit("PUT /personen/{id}", personAendern)
	verwaltung("DELETE /personen/{id}", personLoeschen)

	mitarbeit("GET /gruppen", gruppen)
	mitarbeit("POST /gruppen", gruppeAnlegen)
	mitarbeit("PUT /gruppen/{id}", gruppeAendern)
	verwaltung("DELETE /gruppen/{id}", gruppeLoeschen)
	mitarbeit("GET /gruppen/{id}/personen", gruppenPersonen)
	mitarbeit("POST /gruppen/{id}/personen", zugehoerigkeitAnlegen)
	mitarbeit("POST /zugehoerigkeiten/{id}/beenden", zugehoerigkeitBeenden)

	mitarbeit("GET /termine", termine)
	mitarbeit("POST /termine", terminAnlegen)
	mitarbeit("PUT /termine/{id}", terminAendern)
	mitarbeit("DELETE /termine/{id}", terminLoeschen)

	mitarbeit("GET /aufgaben", aufgaben)
	mitarbeit("POST /aufgaben", aufgabeAnlegen)
	mitarbeit("PUT /aufgaben/{id}", aufgabeAendern)
	mitarbeit("DELETE /aufgaben/{id}", aufgabeLoeschen)

	verwaltung("GET /protokoll", protokoll)
	verwaltung("GET /konten", konten)
	verwaltung("POST /konten", kontoAnlegen)
	verwaltung("PUT /konten/{id}", kontoAendern)
	verwaltung("DELETE /konten/{id}", kontoEntfernen)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { schreiben(w, nil, nichtGefunden) })
	mux.Handle("/", oberflaeche(web))

	// Schutz gegen Anfragen fremder Seiten im Namen angemeldeter Personen
	return kopfzeilen(http.NewCrossOriginProtection().Handler(mux))
}

func imVerein(pfad string) string {
	methode, rest, _ := strings.Cut(pfad, " ")
	return methode + " /api/vereine/{org}" + rest
}

func (s *server) offen(f funktion) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.ausfuehren(&anfrage{Request: r, w: w}, f)
	}
}

func (s *server) angemeldet(f funktion) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		k, err := s.kontoAusSitzung(r)
		if err != nil {
			schreiben(w, nil, err)
			return
		}
		s.ausfuehren(&anfrage{Request: r, w: w, konto: k}, f)
	}
}

// verein prüft, ob das Konto in diesem Verein arbeiten darf. Fremde Vereine wirken wie nicht vorhanden.
func (s *server) verein(rolle string, f funktion) http.HandlerFunc {
	return s.angemeldet(func(a *anfrage) (any, error) {
		a.org = a.PathValue("org")
		var hat string
		err := a.q.QueryRow(`SELECT rolle FROM konto_rolle WHERE konto_id = ? AND org_id = ?`, a.konto.ID, a.org).Scan(&hat)
		if err != nil {
			return nil, ohneZeile(err)
		}
		if rolle != "" && hat != rolle {
			return nil, fehler{http.StatusForbidden, "Das darf nur die Verwaltung dieses Vereins."}
		}
		return f(a)
	})
}

// ausfuehren gibt Änderungen eine Transaktion: Daten und Protokoll entstehen zusammen oder gar nicht.
func (s *server) ausfuehren(a *anfrage, f funktion) {
	a.Body = http.MaxBytesReader(a.w, a.Body, 1<<20)
	if a.Method == http.MethodGet || a.Method == http.MethodHead {
		a.q = s.db
		daten, err := f(a)
		schreiben(a.w, daten, err)
		return
	}
	tx, err := s.db.BeginTx(a.Context(), nil)
	if err != nil {
		schreiben(a.w, nil, err)
		return
	}
	defer tx.Rollback()
	a.q = tx
	daten, err := f(a)
	if err == nil {
		err = tx.Commit()
	}
	schreiben(a.w, daten, err)
}

func schreiben(w http.ResponseWriter, daten any, err error) {
	status := http.StatusOK
	if err != nil {
		var f fehler
		var db *sqlite.Error
		switch {
		case errors.As(err, &f):
		case errors.As(err, &db) && db.Code() == sqlitelib.SQLITE_CONSTRAINT_FOREIGNKEY:
			f = fehler{http.StatusBadRequest, "Ein verknüpfter Eintrag existiert nicht oder wird noch verwendet."}
		case errors.As(err, &db) && (db.Code() == sqlitelib.SQLITE_CONSTRAINT_UNIQUE || db.Code() == sqlitelib.SQLITE_CONSTRAINT_PRIMARYKEY):
			f = fehler{http.StatusConflict, "Das gibt es schon."}
		default:
			slog.Error("Unerwarteter Fehler", "fehler", err)
			f = fehler{http.StatusInternalServerError, "Auf dem Server ist ein Fehler aufgetreten."}
		}
		status, daten = f.status, map[string]string{"fehler": f.text}
	}
	if daten == nil {
		daten = map[string]bool{"ok": true}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(daten); err != nil {
		slog.Warn("Antwort nicht vollständig gesendet", "fehler", err)
	}
}

func (a *anfrage) lesen(ziel any) error {
	if err := json.NewDecoder(a.Body).Decode(ziel); err != nil && !errors.Is(err, io.EOF) {
		return ungueltig("Die Anfrage ist ungültig.")
	}
	return nil
}

// protokollieren hängt ein Ereignis an. Personennamen gehören nicht in den Text.
func (a *anfrage) protokollieren(art, objekt, id, text string) error {
	_, err := a.q.Exec(`INSERT INTO ereignis (org_id, zeitpunkt, konto_id, art, objekt, objekt_id, text) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.org, jetzt(), a.konto.ID, art, objekt, id, text)
	return err
}

// liste führt eine Abfrage aus; jede Zeile wird zu einem Objekt mit den Spaltennamen.
func liste(q datenzugriff, abfrage string, werte ...any) ([]map[string]any, error) {
	rows, err := q.Query(abfrage, werte...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	spalten, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	alle := []map[string]any{}
	for rows.Next() {
		feld := make([]any, len(spalten))
		zeiger := make([]any, len(spalten))
		for i := range feld {
			zeiger[i] = &feld[i]
		}
		if err := rows.Scan(zeiger...); err != nil {
			return nil, err
		}
		zeile := make(map[string]any, len(spalten))
		for i, s := range spalten {
			if n, istZahl := feld[i].(int64); istZahl && s.DatabaseTypeName() == "BOOLEAN" {
				feld[i] = n != 0 // SQLite speichert Ja/Nein als Zahl
			}
			zeile[s.Name()] = feld[i]
		}
		alle = append(alle, zeile)
	}
	return alle, rows.Err()
}

// genauEins meldet „nicht gefunden“, wenn eine Änderung keinen Datensatz getroffen hat.
func genauEins(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err == nil && n == 0 {
		return nichtGefunden
	}
	return err
}

func ohneZeile(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return nichtGefunden
	}
	return err
}

func jetzt() string  { return time.Now().UTC().Format(time.RFC3339) }
func neueID() string { return uuid.Must(uuid.NewV7()).String() }

func kopfzeilen(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := w.Header()
		k.Set("X-Content-Type-Options", "nosniff")
		k.Set("Referrer-Policy", "no-referrer")
		k.Set("X-Robots-Tag", "noindex, nofollow")
		// MUI setzt seine Stile zur Laufzeit, daher 'unsafe-inline' nur bei style-src
		k.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.ServeHTTP(w, r)
	})
}

// oberflaeche liefert die gebaute React-App; unbekannte Pfade bekommen index.html (Navigation im Browser).
func oberflaeche(web fs.FS) http.Handler {
	dateien := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pfad := strings.TrimPrefix(r.URL.Path, "/")
		if info, err := fs.Stat(web, pfad); err == nil && !info.IsDir() && pfad != "index.html" {
			if strings.HasPrefix(pfad, "assets/") { // Dateinamen enthalten eine Prüfsumme
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			dateien.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(pfad, "assets/") {
			http.NotFound(w, r)
			return
		}
		inhalt, err := fs.ReadFile(web, "index.html")
		if err != nil {
			http.Error(w, "Die Oberfläche ist noch nicht gebaut: im Ordner web „npm install“ und „npm run build“ ausführen.", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(inhalt)
	})
}
