package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

func konten(a *anfrage) (any, error) {
	return liste(a.q, `SELECT k.id, k.anmeldename, k.name, r.rolle FROM konto_rolle r JOIN konto k ON k.id = r.konto_id WHERE r.org_id = ? ORDER BY k.name`, a.org)
}

// kontoAnlegen gibt einem neuen Konto Zugang zu diesem Verein. Ohne Passwort wird ein Konto
// hinzugefügt, das es schon gibt (z. B. aus dem anderen Verein); daran ändert sich sonst nichts.
func kontoAnlegen(a *anfrage) (any, error) {
	var e struct{ Name, Anmeldename, Passwort, Rolle string }
	if err := a.lesen(&e); err != nil {
		return nil, err
	}
	if err := rollePruefen(e.Rolle); err != nil {
		return nil, err
	}
	var k konto
	var err error
	if e.Passwort == "" {
		err = a.q.QueryRow(`SELECT id FROM konto WHERE anmeldename = ?`, strings.ToLower(strings.TrimSpace(e.Anmeldename))).Scan(&k.ID)
		if errors.Is(err, sql.ErrNoRows) {
			err = ungueltig("Dieses Konto gibt es noch nicht. Bitte ein Passwort angeben, um es anzulegen.")
		}
	} else {
		k, err = kontoSpeichern(a.q, e.Name, e.Anmeldename, e.Passwort)
	}
	if err != nil {
		return nil, err
	}
	if _, err := a.q.Exec(`INSERT INTO konto_rolle VALUES (?, ?, ?)`, k.ID, a.org, e.Rolle); err != nil {
		return nil, err
	}
	return map[string]string{"id": k.ID}, a.protokollieren("angelegt", "konto", k.ID, "Zugang mit Rolle „"+rollenName[e.Rolle]+"“ erteilt")
}

func kontoAendern(a *anfrage) (any, error) {
	var e struct{ Rolle string }
	if err := a.lesen(&e); err != nil {
		return nil, err
	}
	if err := rollePruefen(e.Rolle); err != nil {
		return nil, err
	}
	id := a.PathValue("id")
	if err := genauEins(a.q.Exec(`UPDATE konto_rolle SET rolle = ? WHERE konto_id = ? AND org_id = ?`, e.Rolle, id, a.org)); err != nil {
		return nil, err
	}
	if err := verwaltungBleibt(a); err != nil {
		return nil, err
	}
	return nil, a.protokollieren("geändert", "konto", id, "Rolle auf „"+rollenName[e.Rolle]+"“ gesetzt")
}

// kontoEntfernen nimmt den Zugang zu diesem Verein; in anderen Vereinen bleibt das Konto nutzbar.
func kontoEntfernen(a *anfrage) (any, error) {
	id := a.PathValue("id")
	if err := genauEins(a.q.Exec(`DELETE FROM konto_rolle WHERE konto_id = ? AND org_id = ?`, id, a.org)); err != nil {
		return nil, err
	}
	if err := verwaltungBleibt(a); err != nil {
		return nil, err
	}
	return nil, a.protokollieren("entfernt", "konto", id, "Zugang zum Verein entfernt")
}

var rollenName = map[string]string{"verwaltung": "Verwaltung", "mitarbeit": "Mitarbeit"}

func rollePruefen(rolle string) error {
	if rollenName[rolle] == "" {
		return ungueltig("Ungültige Rolle.")
	}
	return nil
}

func verwaltungBleibt(a *anfrage) error {
	var n int
	if err := a.q.QueryRow(`SELECT COUNT(*) FROM konto_rolle WHERE org_id = ? AND rolle = 'verwaltung'`, a.org).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return fehler{http.StatusConflict, "Mindestens ein Konto muss die Verwaltung behalten."}
	}
	return nil
}

func protokoll(a *anfrage) (any, error) {
	return liste(a.q, `SELECT e.nr, e.zeitpunkt, e.art, e.objekt, e.text, k.name AS wer,
		(SELECT p.vorname || ' ' || p.nachname FROM person p WHERE e.objekt = 'person' AND p.id = e.objekt_id) AS person
		FROM ereignis e LEFT JOIN konto k ON k.id = e.konto_id WHERE e.org_id = ? ORDER BY e.nr DESC LIMIT 200`, a.org)
}
