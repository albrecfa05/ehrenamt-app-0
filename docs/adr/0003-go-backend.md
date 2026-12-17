# 0003: Backend in Go mit Echo, pgx, golang-migrate und slog

- **Status:** angenommen, teilweise ersetzt durch [0010](0010-sqlc.md) (sqlc statt handgeschriebener Persistenz-Interfaces)
- **Datum:** 2026-12-17

## Kontext

Der Pilot war ein Node.js-Server ohne Abhängigkeiten. Für den dauerhaften Betrieb wollen wir statische Typen, ein einzelnes, kleines Deployment-Artefakt und eine Bibliothekslandschaft, die wir aus anderen Projekten kennen.

## Entscheidung

- **Go** (Version laut `backend/go.mod`), ein Binary `cmd/server`.
- **Echo v4** als HTTP-Framework (Routing, Middleware, JSON).
- **pgx v5** (`pgxpool`) als Datenbanktreiber, SQL wird explizit geschrieben.
- **golang-migrate** mit eingebetteten SQL-Migrationen (`go:embed`); das Backend migriert beim Start.
- **log/slog** für strukturiertes Logging (JSON in Produktion, Text lokal).
- Konfiguration über **Umgebungsvariablen** (12-Factor), gelesen in `internal/config` mit der Standardbibliothek.

Aufbau:

- `internal/httpapi` – Routen und Handler, validiert Eingaben an der Grenze.
- `internal/<fachgebiet>/` – Fachlogik; definiert die Interfaces für die Persistenz, die SQL-Implementierung erfüllt sie.
- Geschäftsregeln (Berechtigungen, Sperrlisten, Freigaben) gehören in die Fachlogik, nicht in Trigger, Stored Procedures oder das Frontend.

## Konsequenzen

- Ein statisch gelinktes Binary, Container-Image auf Distroless-Basis.
- Handler und Fachlogik sind ohne Datenbank testbar, weil sie gegen Interfaces arbeiten.
- Migration beim Start ist für eine einzelne Instanz einfach. Laufen später mehrere Instanzen, wird die Migration ein eigener Schritt im Deployment.

## Verworfene Alternativen

- **sqlc** für generierte Queries – sinnvoll, sobald es viele Queries gibt; dann per neuem ADR.
- **Viper** für Konfiguration – für eine Handvoll Variablen unnötig.
- **gin/chi/fiber** – Echo ist bekannt aus anderen Projekten im Team; funktional gleichwertig.
- **Node.js/TypeScript wie im Pilot** – ginge, aber Go liefert einfacheren Betrieb und die Teamerfahrung liegt dort.
