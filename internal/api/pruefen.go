package api

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// pruefer merkt sich den ersten Fehler, damit die Prüfungen lesbar untereinander stehen.
type pruefer struct{ err error }

func (p *pruefer) fehler(text string) {
	if p.err == nil {
		p.err = ungueltig(text)
	}
}

func (p *pruefer) text(name, wert string, pflicht bool, max int) string {
	wert = strings.TrimSpace(wert)
	if pflicht && wert == "" {
		p.fehler("Bitte " + name + " angeben.")
	}
	if utf8.RuneCountInString(wert) > max {
		p.fehler(name + " ist zu lang.")
	}
	return wert
}

func (p *pruefer) auswahl(name, wert string, erlaubt ...string) {
	if !slices.Contains(erlaubt, wert) {
		p.fehler("Ungültiger Wert für " + name + ".")
	}
}

// zeitpunkt nimmt eine Zeit mit Zeitzone und speichert sie in UTC. Leer ergibt NULL.
func (p *pruefer) zeitpunkt(name, wert string, pflicht bool) any {
	if wert == "" && !pflicht {
		return nil
	}
	t, err := time.Parse(time.RFC3339, wert)
	if err != nil {
		p.fehler("Bitte " + name + " mit Datum und Uhrzeit angeben.")
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}

func (p *pruefer) datum(name, wert string) any {
	if wert == "" {
		return nil
	}
	if _, err := time.Parse(time.DateOnly, wert); err != nil {
		p.fehler("Ungültiges Datum für " + name + ".")
		return nil
	}
	return wert
}

func oderNull(wert string) any {
	if wert == "" {
		return nil
	}
	return wert
}
