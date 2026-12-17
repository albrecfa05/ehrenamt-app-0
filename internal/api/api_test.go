package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/albrecfa05/ehrenamt-app-0/internal/ablage"
)

type client struct {
	t    *testing.T
	base string
	c    *http.Client
}

func (c *client) ruf(methode, pfad string, body any, status int) any {
	c.t.Helper()
	roh, _ := json.Marshal(body)
	r, _ := http.NewRequest(methode, c.base+pfad, bytes.NewReader(roh))
	res, err := c.c.Do(r)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	var daten any
	json.NewDecoder(res.Body).Decode(&daten)
	if res.StatusCode != status {
		c.t.Fatalf("%s %s: Status %d statt %d: %v", methode, pfad, res.StatusCode, status, daten)
	}
	return daten
}

type m = map[string]any

func id(v any) string { return v.(m)["id"].(string) }

func starten(t *testing.T, opt Optionen) (*sql.DB, func() *client) {
	db, err := ablage.Oeffnen(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Neu(db, fstest.MapFS{"index.html": {Data: []byte("<html>app</html>")}, "assets/a.js": {Data: []byte("x")}}, opt))
	t.Cleanup(func() { srv.Close(); db.Close() })
	return db, func() *client {
		jar, _ := cookiejar.New(nil)
		return &client{t, srv.URL, &http.Client{Jar: jar}}
	}
}

// eingerichtetMit legt zwei Vereine an und liefert die Pfade dazu.
func eingerichtetMit(t *testing.T) (*sql.DB, func() *client, *client, string, string) {
	db, neu := starten(t, Optionen{})
	c := neu()
	c.ruf("POST", "/api/einrichten", m{"name": "Erste Person", "anmeldename": "Erste", "passwort": "1", "vereine": []string{"Verein A", "Verein B", " "}}, 200)
	v := c.ruf("GET", "/api/ich", nil, 200).(m)["vereine"].([]any)
	if len(v) != 2 {
		t.Fatalf("erwartet 2 Vereine, bekommen %v", v)
	}
	return db, neu, c, "/api/vereine/" + id(v[0]), "/api/vereine/" + id(v[1])
}

func TestEinrichtenUndAnmelden(t *testing.T) {
	_, neu := starten(t, Optionen{EinrichtungsCode: "geheim"})
	c := neu()
	if s := c.ruf("GET", "/api/status", nil, 200).(m); s["eingerichtet"] != false || s["code_noetig"] != true {
		t.Fatal(s)
	}
	e := m{"name": "A", "anmeldename": "a", "passwort": "1", "vereine": []string{"V"}}
	c.ruf("POST", "/api/einrichten", e, 403)
	e["code"] = "geheim"
	e["vereine"] = []string{}
	c.ruf("POST", "/api/einrichten", e, 400)
	if c.ruf("GET", "/api/status", nil, 200).(m)["eingerichtet"] != false {
		t.Fatal("gescheiterte Einrichtung hat ein Konto hinterlassen")
	}
	e["vereine"] = []string{"V"}
	c.ruf("POST", "/api/einrichten", e, 200)
	c.ruf("POST", "/api/einrichten", e, 409)

	c.ruf("POST", "/api/abmelden", nil, 200)
	c.ruf("GET", "/api/ich", nil, 401)
	c.ruf("POST", "/api/anmelden", m{"anmeldename": "a", "passwort": "falsch"}, 401)
	c.ruf("POST", "/api/anmelden", m{"anmeldename": " A ", "passwort": "1"}, 200)

	anderes := neu()
	anderes.ruf("POST", "/api/anmelden", m{"anmeldename": "a", "passwort": "1"}, 200)
	c.ruf("POST", "/api/passwort", m{"bisher": "falsch", "neu": "2"}, 400)
	c.ruf("POST", "/api/passwort", m{"bisher": "1", "neu": ""}, 400)
	c.ruf("POST", "/api/passwort", m{"bisher": "1", "neu": "2"}, 200)
	c.ruf("GET", "/api/ich", nil, 200)
	anderes.ruf("GET", "/api/ich", nil, 401)
}

func TestBremse(t *testing.T) {
	_, neu, _, _, _ := eingerichtetMit(t)
	c := neu()
	for range 10 {
		c.ruf("POST", "/api/anmelden", m{"anmeldename": "erste", "passwort": "x"}, 401)
	}
	c.ruf("POST", "/api/anmelden", m{"anmeldename": "erste", "passwort": "1"}, 429)
}

func TestFremdeSeiteWirdAbgelehnt(t *testing.T) {
	_, _, c, a, _ := eingerichtetMit(t)
	r, _ := http.NewRequest("POST", c.base+a+"/personen", strings.NewReader(`{"vorname":"X","nachname":"Y"}`))
	r.Header.Set("Origin", "https://boese.example")
	res, err := c.c.Do(r)
	if err != nil || res.StatusCode != 403 {
		t.Fatal(res, err)
	}
}

func TestVereineSindGetrennt(t *testing.T) {
	_, neu, c, a, b := eingerichtetMit(t)
	person := id(c.ruf("POST", a+"/personen", m{"vorname": "Erfunden", "nachname": "Beispiel"}, 200))
	gruppeB := id(c.ruf("POST", b+"/gruppen", m{"name": "Herren 1", "art": "mannschaft"}, 200))
	// Verweise über Vereinsgrenzen verhindert die Datenbank
	c.ruf("POST", b+"/gruppen/"+gruppeB+"/personen", m{"person_id": person}, 400)
	c.ruf("POST", b+"/aufgaben", m{"titel": "T", "status": "offen", "person_id": person}, 400)
	c.ruf("PUT", b+"/personen/"+person, m{"vorname": "Neu", "nachname": "Name"}, 404)
	c.ruf("DELETE", b+"/personen/"+person, nil, 404)
	if n := len(c.ruf("GET", b+"/personen", nil, 200).([]any)); n != 0 {
		t.Fatal("Person in fremdem Verein sichtbar")
	}

	// Zweites Konto nur in Verein A und ohne Verwaltungsrecht
	k := m{"name": "Zwei", "anmeldename": "zwei", "passwort": "x", "rolle": "mitarbeit"}
	zwei := id(c.ruf("POST", a+"/konten", k, 200))
	c.ruf("POST", a+"/konten", k, 409)
	z := neu()
	z.ruf("POST", "/api/anmelden", m{"anmeldename": "zwei", "passwort": "x"}, 200)
	z.ruf("GET", a+"/personen", nil, 200)
	z.ruf("GET", b+"/personen", nil, 404)
	z.ruf("GET", a+"/protokoll", nil, 403)
	z.ruf("GET", a+"/konten", nil, 403)
	z.ruf("DELETE", a+"/personen/"+person, nil, 403)

	// Bestehendes Konto in Verein B aufnehmen, dann aus A entfernen
	c.ruf("POST", b+"/konten", m{"anmeldename": "gibtsnicht", "rolle": "mitarbeit"}, 400)
	c.ruf("POST", b+"/konten", m{"anmeldename": "zwei", "rolle": "mitarbeit"}, 200)
	z.ruf("GET", b+"/personen", nil, 200)
	c.ruf("DELETE", a+"/konten/"+zwei, nil, 200)
	z.ruf("GET", a+"/personen", nil, 404)
}

func TestVerwaltungBleibtErhalten(t *testing.T) {
	_, _, c, a, _ := eingerichtetMit(t)
	ich := c.ruf("GET", "/api/ich", nil, 200).(m)["konto"].(m)["id"].(string)
	c.ruf("PUT", a+"/konten/"+ich, m{"rolle": "mitarbeit"}, 409)
	c.ruf("DELETE", a+"/konten/"+ich, nil, 409)
	c.ruf("GET", a+"/konten", nil, 200)
}

func TestAblaufMitAufgaben(t *testing.T) {
	db, _, c, a, _ := eingerichtetMit(t)
	person := id(c.ruf("POST", a+"/personen", m{"vorname": "Erfunden", "nachname": "Beispiel", "minderjaehrig": true}, 200))
	gruppe := id(c.ruf("POST", a+"/gruppen", m{"name": "Helfer", "art": "helferkreis"}, 200))
	z := id(c.ruf("POST", a+"/gruppen/"+gruppe+"/personen", m{"person_id": person, "funktion": "Theke"}, 200))
	c.ruf("POST", a+"/gruppen/"+gruppe+"/personen", m{"person_id": person}, 409)
	p := c.ruf("GET", a+"/personen", nil, 200).([]any)[0].(m)
	if p["gruppen"] != "Helfer" || p["minderjaehrig"] != true {
		t.Fatal(p)
	}
	c.ruf("POST", a+"/zugehoerigkeiten/"+z+"/beenden", nil, 200)
	c.ruf("POST", a+"/zugehoerigkeiten/"+z+"/beenden", nil, 404)
	c.ruf("POST", a+"/gruppen/"+gruppe+"/personen", m{"person_id": person}, 200) // wieder aufnehmen geht

	c.ruf("POST", a+"/termine", m{"titel": "X", "art": "spiel", "beginn": "2099-01-02T10:00:00Z", "ende": "2099-01-01T10:00:00Z"}, 400)
	termin := id(c.ruf("POST", a+"/termine", m{"titel": "Heimspiel", "art": "spiel", "beginn": "2099-01-02T19:30:00+01:00", "gruppe_id": gruppe}, 200))
	if b := c.ruf("GET", a+"/termine", nil, 200).([]any)[0].(m)["beginn"]; b != "2099-01-02T18:30:00Z" {
		t.Fatal("Beginn nicht in UTC:", b)
	}

	e := m{"titel": "Aufbau", "status": "wartet", "person_id": person, "termin_id": termin, "frist": "2020-01-01"}
	c.ruf("POST", a+"/aufgaben", e, 400) // „wartet“ ohne Grund
	e["wartet_auf"] = "Hallenschlüssel"
	aufgabe := id(c.ruf("POST", a+"/aufgaben", e, 200))
	u := c.ruf("GET", a+"/uebersicht", nil, 200).(m)
	if u["zahlen"].(m)["ueberfaellig"] != 1.0 || len(u["termine"].([]any)) != 1 || len(u["aufgaben"].([]any)) != 1 {
		t.Fatal(u)
	}
	e["status"] = "erledigt"
	c.ruf("PUT", a+"/aufgaben/"+aufgabe, e, 200)
	if x := c.ruf("GET", a+"/aufgaben", nil, 200).([]any)[0].(m); x["erledigt_am"] == nil || x["wartet_auf"] != "" {
		t.Fatal(x)
	}

	// Löschen räumt Verweise auf, die Aufgabe bleibt
	c.ruf("DELETE", a+"/personen/"+person, nil, 200)
	c.ruf("DELETE", a+"/gruppen/"+gruppe, nil, 200)
	c.ruf("DELETE", a+"/termine/"+termin, nil, 200)
	if x := c.ruf("GET", a+"/aufgaben", nil, 200).([]any)[0].(m); x["person_id"] != nil || x["termin_id"] != nil {
		t.Fatal(x)
	}

	// Protokoll: vollständig, ohne Namen der gelöschten Person, nicht veränderbar
	roh, _ := json.Marshal(c.ruf("GET", a+"/protokoll", nil, 200))
	if !strings.Contains(string(roh), "wartet → erledigt") || strings.Contains(string(roh), "Beispiel") {
		t.Fatal(string(roh))
	}
	if _, err := db.Exec(`DELETE FROM ereignis`); err == nil {
		t.Fatal("Protokoll ließ sich löschen")
	}
	if _, err := db.Exec(`UPDATE ereignis SET text = ''`); err == nil {
		t.Fatal("Protokoll ließ sich ändern")
	}
}

func TestOberflaeche(t *testing.T) {
	_, neu := starten(t, Optionen{})
	c := neu()
	for pfad, status := range map[string]int{"/": 200, "/aufgaben": 200, "/assets/a.js": 200, "/assets/fehlt.js": 404, "/api/fehlt": 404} {
		res, err := c.c.Get(c.base + pfad)
		if err != nil || res.StatusCode != status {
			t.Errorf("%s: %v %v", pfad, res, err)
		}
	}
}

func TestSicherungUndNeustart(t *testing.T) {
	ordner := t.TempDir()
	for range 2 { // zweites Öffnen darf Migrationen nicht wiederholen
		db, err := ablage.Oeffnen(ordner)
		if err != nil {
			t.Fatal(err)
		}
		if err := ablage.Sichern(db, ordner, 14); err != nil {
			t.Fatal(err)
		}
		db.Close()
	}
	d, err := os.ReadDir(filepath.Join(ordner, "sicherungen"))
	if err != nil || len(d) != 1 {
		t.Fatal(d, err)
	}
}
