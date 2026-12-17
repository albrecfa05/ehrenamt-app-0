package api

import "time"

// Grundgerüst: Personen, Gruppen, Termine, Aufgaben.

func uebersicht(a *anfrage) (any, error) {
	heute := time.Now().Format(time.DateOnly)
	offen, err := liste(a.q, aufgabenAbfrage+` AND a.status <> 'erledigt' ORDER BY a.frist IS NULL, a.frist, a.erstellt LIMIT 8`, a.org)
	if err != nil {
		return nil, err
	}
	// Auch laufende Termine zeigen, solange sie noch nicht zu Ende sind
	naechste, err := liste(a.q, termineAbfrage+` AND COALESCE(t.ende, t.beginn) >= ? ORDER BY t.beginn LIMIT 5`, a.org, jetzt())
	if err != nil {
		return nil, err
	}
	zahlen, err := liste(a.q, `SELECT
		(SELECT COUNT(*) FROM aufgabe WHERE org_id = ?1 AND status <> 'erledigt') AS offen,
		(SELECT COUNT(*) FROM aufgabe WHERE org_id = ?1 AND status <> 'erledigt' AND frist < ?2) AS ueberfaellig,
		(SELECT COUNT(*) FROM aufgabe WHERE org_id = ?1 AND status = 'wartet') AS wartet,
		(SELECT COUNT(*) FROM person WHERE org_id = ?1) AS personen`, a.org, heute)
	if err != nil {
		return nil, err
	}
	return map[string]any{"aufgaben": offen, "termine": naechste, "zahlen": zahlen[0]}, nil
}

// ---------- Personen ----------

func personen(a *anfrage) (any, error) {
	return liste(a.q, `SELECT p.id, p.vorname, p.nachname, p.minderjaehrig,
		(SELECT GROUP_CONCAT(g.name, ', ') FROM gruppenzugehoerigkeit z JOIN gruppe g ON g.id = z.gruppe_id WHERE z.person_id = p.id AND z.bis IS NULL) AS gruppen
		FROM person p WHERE p.org_id = ? ORDER BY p.nachname, p.vorname`, a.org)
}

type personEingabe struct {
	Vorname, Nachname string
	Minderjaehrig     bool
}

func (a *anfrage) person() (personEingabe, error) {
	var e personEingabe
	if err := a.lesen(&e); err != nil {
		return e, err
	}
	var p pruefer
	e.Vorname = p.text("Vorname", e.Vorname, true, 80)
	e.Nachname = p.text("Nachname", e.Nachname, true, 80)
	return e, p.err
}

func personAnlegen(a *anfrage) (any, error) {
	e, err := a.person()
	if err != nil {
		return nil, err
	}
	id := neueID()
	if _, err := a.q.Exec(`INSERT INTO person (id, org_id, vorname, nachname, minderjaehrig, erstellt) VALUES (?, ?, ?, ?, ?, ?)`,
		id, a.org, e.Vorname, e.Nachname, e.Minderjaehrig, jetzt()); err != nil {
		return nil, err
	}
	return map[string]string{"id": id}, a.protokollieren("angelegt", "person", id, "Person angelegt")
}

func personAendern(a *anfrage) (any, error) {
	e, err := a.person()
	if err != nil {
		return nil, err
	}
	id := a.PathValue("id")
	if err := genauEins(a.q.Exec(`UPDATE person SET vorname = ?, nachname = ?, minderjaehrig = ? WHERE id = ? AND org_id = ?`,
		e.Vorname, e.Nachname, e.Minderjaehrig, id, a.org)); err != nil {
		return nil, err
	}
	return nil, a.protokollieren("geändert", "person", id, "Person geändert")
}

// personLoeschen löscht die Person samt Gruppenzugehörigkeiten. Aufgaben bleiben ohne Zuständigkeit stehen.
func personLoeschen(a *anfrage) (any, error) {
	id := a.PathValue("id")
	if _, err := a.q.Exec(`DELETE FROM gruppenzugehoerigkeit WHERE person_id = ? AND org_id = ?`, id, a.org); err != nil {
		return nil, err
	}
	if _, err := a.q.Exec(`UPDATE aufgabe SET person_id = NULL WHERE person_id = ? AND org_id = ?`, id, a.org); err != nil {
		return nil, err
	}
	if err := genauEins(a.q.Exec(`DELETE FROM person WHERE id = ? AND org_id = ?`, id, a.org)); err != nil {
		return nil, err
	}
	return nil, a.protokollieren("gelöscht", "person", id, "Person gelöscht")
}

// ---------- Gruppen ----------

func gruppen(a *anfrage) (any, error) {
	return liste(a.q, `SELECT g.id, g.name, g.art, (SELECT COUNT(*) FROM gruppenzugehoerigkeit z WHERE z.gruppe_id = g.id AND z.bis IS NULL) AS anzahl
		FROM gruppe g WHERE g.org_id = ? ORDER BY g.art, g.name`, a.org)
}

type gruppeEingabe struct{ Name, Art string }

func (a *anfrage) gruppe() (gruppeEingabe, error) {
	var e gruppeEingabe
	if err := a.lesen(&e); err != nil {
		return e, err
	}
	var p pruefer
	e.Name = p.text("Name", e.Name, true, 120)
	p.auswahl("Art", e.Art, "mannschaft", "training", "helferkreis", "gremium", "projekt")
	return e, p.err
}

func gruppeAnlegen(a *anfrage) (any, error) {
	e, err := a.gruppe()
	if err != nil {
		return nil, err
	}
	id := neueID()
	if _, err := a.q.Exec(`INSERT INTO gruppe VALUES (?, ?, ?, ?, ?)`, id, a.org, e.Name, e.Art, jetzt()); err != nil {
		return nil, err
	}
	return map[string]string{"id": id}, a.protokollieren("angelegt", "gruppe", id, "Gruppe „"+e.Name+"“ angelegt")
}

func gruppeAendern(a *anfrage) (any, error) {
	e, err := a.gruppe()
	if err != nil {
		return nil, err
	}
	id := a.PathValue("id")
	if err := genauEins(a.q.Exec(`UPDATE gruppe SET name = ?, art = ? WHERE id = ? AND org_id = ?`, e.Name, e.Art, id, a.org)); err != nil {
		return nil, err
	}
	return nil, a.protokollieren("geändert", "gruppe", id, "Gruppe „"+e.Name+"“ geändert")
}

func gruppeLoeschen(a *anfrage) (any, error) {
	id := a.PathValue("id")
	if _, err := a.q.Exec(`DELETE FROM gruppenzugehoerigkeit WHERE gruppe_id = ? AND org_id = ?`, id, a.org); err != nil {
		return nil, err
	}
	if _, err := a.q.Exec(`UPDATE termin SET gruppe_id = NULL WHERE gruppe_id = ? AND org_id = ?`, id, a.org); err != nil {
		return nil, err
	}
	var name string
	if err := a.q.QueryRow(`DELETE FROM gruppe WHERE id = ? AND org_id = ? RETURNING name`, id, a.org).Scan(&name); err != nil {
		return nil, ohneZeile(err)
	}
	return nil, a.protokollieren("gelöscht", "gruppe", id, "Gruppe „"+name+"“ gelöscht")
}

func gruppenPersonen(a *anfrage) (any, error) {
	return liste(a.q, `SELECT z.id, z.person_id, p.vorname, p.nachname, z.funktion, z.von FROM gruppenzugehoerigkeit z JOIN person p ON p.id = z.person_id
		WHERE z.gruppe_id = ? AND z.org_id = ? AND z.bis IS NULL ORDER BY p.nachname, p.vorname`, a.PathValue("id"), a.org)
}

func zugehoerigkeitAnlegen(a *anfrage) (any, error) {
	var e struct {
		PersonID string `json:"person_id"`
		Funktion string
	}
	if err := a.lesen(&e); err != nil {
		return nil, err
	}
	var p pruefer
	e.Funktion = p.text("Funktion", e.Funktion, false, 60)
	if p.err != nil {
		return nil, p.err
	}
	id := neueID()
	if _, err := a.q.Exec(`INSERT INTO gruppenzugehoerigkeit (id, org_id, gruppe_id, person_id, funktion, von) VALUES (?, ?, ?, ?, ?, ?)`,
		id, a.org, a.PathValue("id"), e.PersonID, e.Funktion, time.Now().Format(time.DateOnly)); err != nil {
		return nil, err
	}
	return map[string]string{"id": id}, a.protokollieren("geändert", "person", e.PersonID, "Zu einer Gruppe hinzugefügt")
}

// zugehoerigkeitBeenden setzt ein Ende, statt zu löschen: So bleibt nachvollziehbar, wer wann dabei war.
func zugehoerigkeitBeenden(a *anfrage) (any, error) {
	var person string
	if err := a.q.QueryRow(`UPDATE gruppenzugehoerigkeit SET bis = ? WHERE id = ? AND org_id = ? AND bis IS NULL RETURNING person_id`,
		time.Now().Format(time.DateOnly), a.PathValue("id"), a.org).Scan(&person); err != nil {
		return nil, ohneZeile(err)
	}
	return nil, a.protokollieren("geändert", "person", person, "Aus einer Gruppe genommen")
}

// ---------- Termine ----------

const termineAbfrage = `SELECT t.id, t.titel, t.art, t.beginn, t.ende, t.ort, t.notiz, t.gruppe_id, g.name AS gruppe
	FROM termin t LEFT JOIN gruppe g ON g.id = t.gruppe_id WHERE t.org_id = ?`

func termine(a *anfrage) (any, error) {
	return liste(a.q, termineAbfrage+` ORDER BY t.beginn`, a.org)
}

type terminEingabe struct {
	Titel, Art, Beginn, Ende, Ort, Notiz string
	GruppeID                             string `json:"gruppe_id"`

	von, bis any // geprüft und in UTC
}

func (a *anfrage) termin() (terminEingabe, error) {
	var e terminEingabe
	if err := a.lesen(&e); err != nil {
		return e, err
	}
	var p pruefer
	e.Titel = p.text("Titel", e.Titel, true, 160)
	e.Ort = p.text("Ort", e.Ort, false, 160)
	e.Notiz = p.text("Notiz", e.Notiz, false, 4000)
	p.auswahl("Art", e.Art, "spiel", "training", "veranstaltung", "sitzung", "sonstiges")
	e.von = p.zeitpunkt("Beginn", e.Beginn, true)
	e.bis = p.zeitpunkt("Ende", e.Ende, false)
	if p.err == nil && e.bis != nil && e.bis.(string) < e.von.(string) {
		p.fehler("Das Ende liegt vor dem Beginn.")
	}
	return e, p.err
}

func terminAnlegen(a *anfrage) (any, error) {
	e, err := a.termin()
	if err != nil {
		return nil, err
	}
	id := neueID()
	if _, err := a.q.Exec(`INSERT INTO termin (id, org_id, titel, art, beginn, ende, ort, notiz, gruppe_id, erstellt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, a.org, e.Titel, e.Art, e.von, e.bis, e.Ort, e.Notiz, oderNull(e.GruppeID), jetzt()); err != nil {
		return nil, err
	}
	return map[string]string{"id": id}, a.protokollieren("angelegt", "termin", id, "Termin „"+e.Titel+"“ angelegt")
}

func terminAendern(a *anfrage) (any, error) {
	e, err := a.termin()
	if err != nil {
		return nil, err
	}
	id := a.PathValue("id")
	if err := genauEins(a.q.Exec(`UPDATE termin SET titel = ?, art = ?, beginn = ?, ende = ?, ort = ?, notiz = ?, gruppe_id = ? WHERE id = ? AND org_id = ?`,
		e.Titel, e.Art, e.von, e.bis, e.Ort, e.Notiz, oderNull(e.GruppeID), id, a.org)); err != nil {
		return nil, err
	}
	return nil, a.protokollieren("geändert", "termin", id, "Termin „"+e.Titel+"“ geändert")
}

func terminLoeschen(a *anfrage) (any, error) {
	id := a.PathValue("id")
	if _, err := a.q.Exec(`UPDATE aufgabe SET termin_id = NULL WHERE termin_id = ? AND org_id = ?`, id, a.org); err != nil {
		return nil, err
	}
	var titel string
	if err := a.q.QueryRow(`DELETE FROM termin WHERE id = ? AND org_id = ? RETURNING titel`, id, a.org).Scan(&titel); err != nil {
		return nil, ohneZeile(err)
	}
	return nil, a.protokollieren("gelöscht", "termin", id, "Termin „"+titel+"“ gelöscht")
}

// ---------- Aufgaben ----------

const aufgabenAbfrage = `SELECT a.id, a.titel, a.beschreibung, a.status, a.wartet_auf, a.frist, a.person_id, a.termin_id, a.erledigt_am,
	p.vorname || ' ' || p.nachname AS person, t.titel AS termin
	FROM aufgabe a LEFT JOIN person p ON p.id = a.person_id LEFT JOIN termin t ON t.id = a.termin_id WHERE a.org_id = ?`

func aufgaben(a *anfrage) (any, error) {
	return liste(a.q, aufgabenAbfrage+` ORDER BY a.status = 'erledigt', a.erledigt_am DESC, a.frist IS NULL, a.frist, a.erstellt`, a.org)
}

type aufgabeEingabe struct {
	Titel, Beschreibung, Status, Frist string
	WartetAuf                          string `json:"wartet_auf"`
	PersonID                           string `json:"person_id"`
	TerminID                           string `json:"termin_id"`

	bis any // geprüfte Frist
}

func (a *anfrage) aufgabe() (aufgabeEingabe, error) {
	var e aufgabeEingabe
	if err := a.lesen(&e); err != nil {
		return e, err
	}
	var p pruefer
	e.Titel = p.text("Titel", e.Titel, true, 160)
	e.Beschreibung = p.text("Beschreibung", e.Beschreibung, false, 4000)
	e.WartetAuf = p.text("„Wartet auf“", e.WartetAuf, false, 160)
	p.auswahl("Status", e.Status, "offen", "in_arbeit", "wartet", "erledigt")
	if e.Status == "wartet" && e.WartetAuf == "" {
		p.fehler("Bitte angeben, worauf die Aufgabe wartet.")
	}
	if e.Status != "wartet" {
		e.WartetAuf = ""
	}
	e.bis = p.datum("Frist", e.Frist)
	return e, p.err
}

func aufgabeAnlegen(a *anfrage) (any, error) {
	e, err := a.aufgabe()
	if err != nil {
		return nil, err
	}
	id := neueID()
	if _, err := a.q.Exec(`INSERT INTO aufgabe (id, org_id, titel, beschreibung, status, wartet_auf, frist, person_id, termin_id, erledigt_am, erstellt)
		VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, CASE WHEN ?5 = 'erledigt' THEN ?10 END, ?10)`,
		id, a.org, e.Titel, e.Beschreibung, e.Status, e.WartetAuf, e.bis, oderNull(e.PersonID), oderNull(e.TerminID), jetzt()); err != nil {
		return nil, err
	}
	return map[string]string{"id": id}, a.protokollieren("angelegt", "aufgabe", id, "Aufgabe „"+e.Titel+"“ angelegt")
}

func aufgabeAendern(a *anfrage) (any, error) {
	e, err := a.aufgabe()
	if err != nil {
		return nil, err
	}
	id := a.PathValue("id")
	var vorher string
	if err := a.q.QueryRow(`SELECT status FROM aufgabe WHERE id = ? AND org_id = ?`, id, a.org).Scan(&vorher); err != nil {
		return nil, ohneZeile(err)
	}
	if _, err := a.q.Exec(`UPDATE aufgabe SET titel = ?3, beschreibung = ?4, status = ?5, wartet_auf = ?6, frist = ?7, person_id = ?8, termin_id = ?9,
		erledigt_am = CASE WHEN ?5 = 'erledigt' THEN COALESCE(erledigt_am, ?10) END WHERE id = ?1 AND org_id = ?2`,
		id, a.org, e.Titel, e.Beschreibung, e.Status, e.WartetAuf, e.bis, oderNull(e.PersonID), oderNull(e.TerminID), jetzt()); err != nil {
		return nil, err
	}
	text := "Aufgabe „" + e.Titel + "“ geändert"
	if vorher != e.Status {
		text = "Aufgabe „" + e.Titel + "“: " + statusName[vorher] + " → " + statusName[e.Status]
	}
	return nil, a.protokollieren("geändert", "aufgabe", id, text)
}

var statusName = map[string]string{"offen": "offen", "in_arbeit": "in Arbeit", "wartet": "wartet", "erledigt": "erledigt"}

func aufgabeLoeschen(a *anfrage) (any, error) {
	id := a.PathValue("id")
	var titel string
	if err := a.q.QueryRow(`DELETE FROM aufgabe WHERE id = ? AND org_id = ? RETURNING titel`, id, a.org).Scan(&titel); err != nil {
		return nil, ohneZeile(err)
	}
	return nil, a.protokollieren("gelöscht", "aufgabe", id, "Aufgabe „"+titel+"“ gelöscht")
}
