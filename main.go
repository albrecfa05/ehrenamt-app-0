// VereinXeins – die App fürs Ehrenamt.
package main

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/albrecfa05/ehrenamt-app-0/internal/ablage"
	"github.com/albrecfa05/ehrenamt-app-0/internal/api"
	"github.com/albrecfa05/ehrenamt-app-0/web"
)

func main() {
	if err := starten(); err != nil {
		slog.Error("Beendet", "fehler", err)
		os.Exit(1)
	}
}

func starten() error {
	ordner := cmp.Or(os.Getenv("DATEN_ORDNER"), "data")
	host := cmp.Or(os.Getenv("HOST"), "127.0.0.1")
	port := cmp.Or(os.Getenv("PORT"), "8080")
	code := os.Getenv("EINRICHTUNGS_CODE")

	db, err := ablage.Oeffnen(ordner)
	if err != nil {
		return err
	}
	defer db.Close()

	// Sobald die App im Netz erreichbar ist, darf nicht irgendwer das erste Konto anlegen
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) && code == "" {
		var konten int
		if err := db.QueryRow(`SELECT COUNT(*) FROM konto`).Scan(&konten); err != nil {
			return err
		}
		if konten == 0 {
			return errors.New("für den ersten Start im Netz EINRICHTUNGS_CODE setzen")
		}
	}

	ctx, ende := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer ende()
	go func() {
		for {
			if err := ablage.Sichern(db, ordner, 14); err != nil {
				slog.Error("Sicherung fehlgeschlagen", "fehler", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Hour):
			}
		}
	}()

	srv := &http.Server{
		Addr:              net.JoinHostPort(host, port),
		Handler:           api.Neu(db, web.Dateien(), api.Optionen{SicheresCookie: os.Getenv("SICHERES_COOKIE") == "1", EinrichtungsCode: code}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		frist, stopp := context.WithTimeout(context.Background(), 10*time.Second)
		defer stopp()
		srv.Shutdown(frist)
	}()
	slog.Info("VereinXeins läuft", "adresse", "http://"+net.JoinHostPort(host, port))
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
