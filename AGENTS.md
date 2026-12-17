# Hinweise für Coding-Agents

## Einstieg

Ehrenamts-App: Aufgaben, Abläufe und Ablage für Ehrenamtliche in Vereinen und Bezirk. Monorepo mit `backend/` (Go), `frontend/` (React + MUI), `docs/`.

Vor Änderungen lesen: [docs/README.md](docs/README.md) und die dort verlinkte Seite für den betroffenen Bereich, insbesondere [docs/architektur.md](docs/architektur.md) („Ein neues Fachpaket anlegen“) und [docs/berechtigungen.md](docs/berechtigungen.md). Technologieentscheidungen stehen in [docs/adr/](docs/adr/README.md) und sind verbindlich; Abweichungen nur über einen neuen ADR. Versionen kommen aus `backend/go.mod`, `frontend/package.json` und den Dockerfiles – nicht aus der Doku.

Code, Tests und Spezifikation bestimmen das tatsächliche Verhalten. Widerspricht die Doku, Doku im selben Change korrigieren.

## Starten und prüfen

```bash
make up       # db + backend + frontend mit Hot Reload (Docker)
make seed     # leere lokale DB: Konten admin, zuarbeit, bezirk (Passwort <name>-passwort)
make gen      # nach Änderungen an openapi.yaml, queries/*.sql oder Migrationen
make check    # Lint, Typecheck, Tests (inkl. Postgres), Builds – vor jedem Push
```

Frontend: http://localhost:15173 · Backend: http://localhost:18080/api/health · Postgres: `localhost:55432`. Details in [docs/lokale-entwicklung.md](docs/lokale-entwicklung.md).

Vor „fertig“: `make check` ausführen und das Ergebnis berichten. Was nicht lokal laufen konnte, ausdrücklich nennen.

## Konventionen

- **Kommentare:** Code soll ohne Kommentar verständlich sein. Kommentare nur für das *Warum* an nicht offensichtlichen Stellen. Keine Was-Kommentare, keine Ticketnummern, keine Änderungsgeschichte. Zusammenhänge gehören in `docs/` ([ADR-0007](docs/adr/0007-doku-statt-kommentare.md)).
- **Sprache:** Bezeichner, Commits und PRs auf Englisch. Doku, UI-Texte und Fehlermeldungen (`apperr`) auf Deutsch.
- **Doku pflegen:** Ändert sich Verhalten, API, Konfiguration, Berechtigungen oder Datenmodell, im selben Change die betroffene Seite aktualisieren. Doku beschreibt den aktuellen Stand – Veraltetes ersetzen, nicht mit „UPDATE“ ergänzen. Neue Architekturentscheidung → neuer ADR.
- **Generierter Code** (`backend/internal/api`, `backend/internal/store/*.gen.go`, `frontend/src/api/gen`) wird nie von Hand geändert.

### Backend

- API-Änderungen beginnen in `backend/api/openapi.yaml`. Formale Validierung (Pflichtfelder, Längen, Enums) gehört dorthin.
- Ein Fachgebiet = ein Paket `internal/<fachgebiet>/` mit `service.go` (Regeln) und `handler.go` (API-Übersetzung). SQL in `internal/store/queries/<fachgebiet>.sql`.
- Jeder Service-Aufruf bekommt den `access.Principal` und prüft Berechtigung und Bereich selbst (`access.RequireAdmin`, `access.RequireArea`). Nie nur im Frontend.
- Jede Änderung läuft in `database.InTx` und schreibt dort `audit.Record`. Kein Protokolleintrag ohne Änderung, keine Änderung ohne Protokolleintrag.
- Fehler für Nutzer über `apperr` (stabiler Code, deutsche Meldung); alles andere mit `fmt.Errorf("...: %w", err)` umhüllen. Cleanup-Fehler explizit behandeln (`defer func() { _ = x.Close() }()`).
- Schema nur über neue Migrationen. Gemergte Migrationen nie ändern. Keine Geschäftslogik in Triggern oder Stored Procedures.
- Neue Endpunkte brauchen Integrationstests gegen Postgres, inklusive der Fälle „falsche Rolle“ und „fremder Bereich“.

### Frontend

- Komponenten aus MUI, Styling über das Theme (`src/app/theme.ts`) und die `sx`-Prop. Keine eigenen Basiskomponenten, wenn MUI eine hat.
- API-Zugriffe nur über die generierten Optionen aus `src/api/gen/@tanstack/react-query.gen` bzw. das SDK. Nach Mutationen die betroffenen Query-Keys invalidieren.
- Neue Seiten in `src/features/<feature>/`, Route in `src/app/router.tsx`, Navigation in `src/app/AppShell.tsx`. Tests daneben (`*.test.tsx`).
- TypeScript strict; kein `any`, kein `@ts-ignore` ohne Begründung.

## Grenzen

- Keine Secrets ins Repository; `.env` ist ignoriert, `.env.example` enthält nur lokale Platzhalter.
- Keine neuen Top-Level-Werkzeuge (Taskrunner, Workspace-Tools, ORMs, State-Libraries) ohne ADR.
- Fachlicher Rahmen und Grundsätze aus dem Pilot: [docs/fachlicher-umfang.md](docs/fachlicher-umfang.md). Insbesondere: Zahlungen und Bankvorgänge werden nie automatisiert, Mails entstehen nur als Entwurf.
