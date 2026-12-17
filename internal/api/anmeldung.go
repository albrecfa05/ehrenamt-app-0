package api

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	cookieName    = "vx_sitzung"
	sitzungsDauer = 30 * 24 * time.Hour
	// Argon2id nach OWASP-Empfehlung
	argonZeit, argonSpeicher, argonFaeden = 2, 19 * 1024, 1
)

type konto struct {
	ID          string `json:"id"`
	Anmeldename string `json:"anmeldename"`
	Name        string `json:"name"`
}

func passwortHash(passwort string) string {
	salz := make([]byte, 16)
	rand.Read(salz)
	h := argon2.IDKey([]byte(passwort), salz, argonZeit, argonSpeicher, argonFaeden, 32)
	b := base64.RawStdEncoding
	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", argonZeit, argonSpeicher, argonFaeden, b.EncodeToString(salz), b.EncodeToString(h))
}

func passwortStimmt(passwort, gespeichert string) bool {
	t := strings.Split(gespeichert, "$")
	if len(t) != 6 || t[0] != "argon2id" {
		return false
	}
	var zeit, speicher uint32
	var faeden uint8
	if _, err := fmt.Sscan(t[1]+" "+t[2]+" "+t[3], &zeit, &speicher, &faeden); err != nil {
		return false
	}
	salz, err1 := base64.RawStdEncoding.DecodeString(t[4])
	soll, err2 := base64.RawStdEncoding.DecodeString(t[5])
	if err1 != nil || err2 != nil {
		return false
	}
	ist := argon2.IDKey([]byte(passwort), salz, zeit, speicher, faeden, uint32(len(soll)))
	return subtle.ConstantTimeCompare(ist, soll) == 1
}

// Wird bei unbekanntem Anmeldenamen geprüft, damit die Antwortzeit nichts verrät.
var blindHash = sync.OnceValue(func() string { return passwortHash("unbekannt") })

func tokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func (s *server) sitzungStarten(a *anfrage, kontoID string) error {
	token := rand.Text() + rand.Text()
	ablauf := time.Now().Add(sitzungsDauer)
	if _, err := a.q.Exec(`DELETE FROM sitzung WHERE ablauf < ?`, jetzt()); err != nil {
		return err
	}
	if _, err := a.q.Exec(`INSERT INTO sitzung VALUES (?, ?, ?)`, tokenHash(token), kontoID, ablauf.UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	s.cookie(a.w, token, ablauf)
	return nil
}

func (s *server) cookie(w http.ResponseWriter, wert string, ablauf time.Time) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: wert, Path: "/", Expires: ablauf, HttpOnly: true, Secure: s.opt.SicheresCookie, SameSite: http.SameSiteLaxMode})
}

func (s *server) kontoAusSitzung(r *http.Request) (konto, error) {
	var k konto
	nichtAngemeldet := fehler{http.StatusUnauthorized, "Bitte anmelden."}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return k, nichtAngemeldet
	}
	err = s.db.QueryRow(`SELECT k.id, k.anmeldename, k.name FROM sitzung s JOIN konto k ON k.id = s.konto_id
		WHERE s.token_hash = ? AND s.ablauf > ? AND k.aktiv`, tokenHash(c.Value), jetzt()).Scan(&k.ID, &k.Anmeldename, &k.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return k, nichtAngemeldet
	}
	return k, err
}

func eingerichtet(q datenzugriff) (bool, error) {
	var n int
	err := q.QueryRow(`SELECT COUNT(*) FROM konto`).Scan(&n)
	return n > 0, err
}

func (s *server) status(a *anfrage) (any, error) {
	ja, err := eingerichtet(a.q)
	return map[string]bool{"eingerichtet": ja, "code_noetig": !ja && s.opt.EinrichtungsCode != ""}, err
}

// einrichten legt einmalig die Vereine und das erste Konto an.
func (s *server) einrichten(a *anfrage) (any, error) {
	var e struct {
		Name, Anmeldename, Passwort, Code string
		Vereine                           []string
	}
	if err := a.lesen(&e); err != nil {
		return nil, err
	}
	if ja, err := eingerichtet(a.q); err != nil {
		return nil, err
	} else if ja {
		return nil, fehler{http.StatusConflict, "Die App ist schon eingerichtet."}
	}
	if s.opt.EinrichtungsCode != "" && subtle.ConstantTimeCompare([]byte(e.Code), []byte(s.opt.EinrichtungsCode)) != 1 {
		return nil, fehler{http.StatusForbidden, "Der Einrichtungscode stimmt nicht."}
	}
	k, err := kontoSpeichern(a.q, e.Name, e.Anmeldename, e.Passwort)
	if err != nil {
		return nil, err
	}
	a.konto = k
	angelegt := 0
	for _, name := range e.Vereine {
		var p pruefer
		name = p.text("Verein", name, false, 120)
		if p.err != nil {
			return nil, p.err
		}
		if name == "" {
			continue
		}
		a.org = neueID()
		if _, err := a.q.Exec(`INSERT INTO organisation VALUES (?, ?, ?)`, a.org, name, jetzt()); err != nil {
			return nil, err
		}
		if _, err := a.q.Exec(`INSERT INTO konto_rolle VALUES (?, ?, 'verwaltung')`, k.ID, a.org); err != nil {
			return nil, err
		}
		if err := a.protokollieren("angelegt", "verein", a.org, "Verein „"+name+"“ eingerichtet"); err != nil {
			return nil, err
		}
		angelegt++
	}
	if angelegt == 0 {
		return nil, ungueltig("Bitte mindestens einen Verein angeben.")
	}
	return nil, s.sitzungStarten(a, k.ID)
}

// kontoSpeichern legt ein Konto an. In der Testphase gibt es keine Passwort-Vorgaben, es darf nur nicht leer sein.
func kontoSpeichern(q datenzugriff, name, anmeldename, passwort string) (konto, error) {
	var p pruefer
	k := konto{ID: neueID(), Name: p.text("Name", name, true, 120), Anmeldename: strings.ToLower(p.text("Anmeldename", anmeldename, true, 60))}
	passwortPruefen(&p, passwort)
	if p.err != nil {
		return k, p.err
	}
	_, err := q.Exec(`INSERT INTO konto (id, anmeldename, name, passwort_hash, erstellt) VALUES (?, ?, ?, ?, ?)`, k.ID, k.Anmeldename, k.Name, passwortHash(passwort), jetzt())
	return k, err
}

func passwortPruefen(p *pruefer, passwort string) {
	if passwort == "" {
		p.fehler("Bitte ein Passwort angeben.")
	}
	if len(passwort) > 500 {
		p.fehler("Das Passwort ist zu lang.")
	}
}

func (s *server) anmelden(a *anfrage) (any, error) {
	var e struct{ Anmeldename, Passwort string }
	if err := a.lesen(&e); err != nil {
		return nil, err
	}
	name := strings.ToLower(strings.TrimSpace(e.Anmeldename))
	if len(e.Passwort) > 500 || len(name) > 300 {
		return nil, ungueltig("Die Anfrage ist ungültig.")
	}
	ip, _, _ := net.SplitHostPort(a.RemoteAddr)
	wer := name + "|" + ip
	if !s.bremse.erlaubt(wer) {
		return nil, fehler{http.StatusTooManyRequests, "Zu viele Fehlversuche. Bitte in ein paar Minuten noch einmal versuchen."}
	}
	var id, hash string
	var aktiv bool
	err := a.q.QueryRow(`SELECT id, passwort_hash, aktiv FROM konto WHERE anmeldename = ?`, name).Scan(&id, &hash, &aktiv)
	if errors.Is(err, sql.ErrNoRows) {
		hash = blindHash()
	} else if err != nil {
		return nil, err
	}
	if !passwortStimmt(e.Passwort, hash) || !aktiv {
		s.bremse.fehlversuch(wer)
		return nil, fehler{http.StatusUnauthorized, "Anmeldename oder Passwort stimmt nicht."}
	}
	s.bremse.vergessen(wer)
	return nil, s.sitzungStarten(a, id)
}

func (s *server) abmelden(a *anfrage) (any, error) {
	if c, err := a.Cookie(cookieName); err == nil {
		if _, err := a.q.Exec(`DELETE FROM sitzung WHERE token_hash = ?`, tokenHash(c.Value)); err != nil {
			return nil, err
		}
	}
	s.cookie(a.w, "", time.Unix(1, 0))
	return nil, nil
}

func (s *server) ich(a *anfrage) (any, error) {
	vereine, err := liste(a.q, `SELECT o.id, o.name, r.rolle FROM konto_rolle r JOIN organisation o ON o.id = r.org_id WHERE r.konto_id = ? ORDER BY o.name`, a.konto.ID)
	return map[string]any{"konto": a.konto, "vereine": vereine}, err
}

// passwortAendern beendet alle Sitzungen des Kontos und startet für dieses Gerät eine neue.
func (s *server) passwortAendern(a *anfrage) (any, error) {
	var e struct{ Bisher, Neu string }
	if err := a.lesen(&e); err != nil {
		return nil, err
	}
	var p pruefer
	passwortPruefen(&p, e.Neu)
	if p.err != nil {
		return nil, p.err
	}
	var hash string
	if err := a.q.QueryRow(`SELECT passwort_hash FROM konto WHERE id = ?`, a.konto.ID).Scan(&hash); err != nil {
		return nil, err
	}
	if len(e.Bisher) > 500 || !passwortStimmt(e.Bisher, hash) {
		return nil, ungueltig("Das bisherige Passwort stimmt nicht.")
	}
	if _, err := a.q.Exec(`UPDATE konto SET passwort_hash = ? WHERE id = ?`, passwortHash(e.Neu), a.konto.ID); err != nil {
		return nil, err
	}
	if _, err := a.q.Exec(`DELETE FROM sitzung WHERE konto_id = ?`, a.konto.ID); err != nil {
		return nil, err
	}
	return nil, s.sitzungStarten(a, a.konto.ID)
}

// bremse sperrt nach zehn Fehlversuchen für fünf Minuten.
type bremse struct {
	mu       sync.Mutex
	versuche map[string]versuch
}

type versuch struct {
	anzahl int
	bis    time.Time
}

func neueBremse() *bremse { return &bremse{versuche: map[string]versuch{}} }

func (b *bremse) erlaubt(wer string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	v, da := b.versuche[wer]
	return !da || v.anzahl < 10 || time.Now().After(v.bis)
}

func (b *bremse) fehlversuch(wer string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for k, v := range b.versuche { // Abgelaufenes wegräumen
		if time.Now().After(v.bis) {
			delete(b.versuche, k)
		}
	}
	b.versuche[wer] = versuch{b.versuche[wer].anzahl + 1, time.Now().Add(5 * time.Minute)}
}

func (b *bremse) vergessen(wer string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.versuche, wer)
}
