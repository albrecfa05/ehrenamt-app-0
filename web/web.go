// Package web bettet die gebaute Oberfläche (web/dist) in das Programm ein.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dateien liefert die Oberfläche.
func Dateien() fs.FS {
	f, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // kann nur bei einem Baufehler passieren
	}
	return f
}
