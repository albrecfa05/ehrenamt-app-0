# Hinweise für Coding-Agents

## Einstieg

Ehrenamts-App: Aufgaben, Abläufe und Ablage für Ehrenamtliche in Vereinen und Bezirk. Monorepo mit `backend/` (Go), `frontend/` (React + MUI), `docs/`.

Vor Änderungen lesen: [docs/README.md](docs/README.md) und die dort verlinkte Seite für den betroffenen Bereich. Technologieentscheidungen stehen in [docs/adr/](docs/adr/README.md) und sind verbindlich; Abweichungen nur über einen neuen ADR. Versionen kommen aus `backend/go.mod`, `frontend/package.json` und den Dockerfiles – nicht aus der Doku.

Code, Tests und Manifeste bestimmen das tatsächliche Verhalten. Widerspricht die Doku, Doku im selben Change korrigieren.

## Starten und prüfen

```bash
make up       # db + backend + frontend mit Hot Reload (Docker)
make check    # Lint, Typecheck, Tests, Frontend-Build – vor jedem Push
```

Frontend: http://localhost:15173 · Backend: http://localhost:18080/api/health · Postgres: `localhost:55432`. Details in [docs/lokale-entwicklung.md](docs/lokale-entwicklung.md).

Vor „fertig“: `make check` ausführen und Ergebnis berichten. Was nicht lokal laufen konnte, ausdrücklich nennen.

## Konventionen

- **Kommentare:** Code soll ohne Kommentar verständlich sein. Kommentare nur für das *Warum* an nicht offensichtlichen Stellen. Keine Was-Kommentare, keine Ticketnummern, keine Änderungsgeschichte. Zusammenhänge gehören in `docs/` ([ADR-0007](docs/adr/0007-doku-statt-kommentare.md)).
- **Sprache:** Bezeichner, Commits und PRs auf Englisch. Doku und UI-Texte auf Deutsch.
- **Doku pflegen:** Ändert sich Verhalten, API, Konfiguration oder Datenmodell, im selben Change `docs/architektur.md` (bzw. die betroffene Seite) aktualisieren. Doku beschreibt den aktuellen Stand – Veraltetes ersetzen, nicht mit „UPDATE“ ergänzen. Neue Architekturentscheidung → neuer ADR.

### Backend

- Fachlogik in `internal/<fachgebiet>/`; sie definiert die Interfaces, die die Datenbankschicht erfüllt. `internal/httpapi` validiert Eingaben und ruft Fachlogik auf – keine SQL-Details im Handler.
- Berechtigungen und Schutzregeln (Bereichstrennung, gesperrte Aktionen) werden im Backend durchgesetzt, nie nur im Frontend. Keine Geschäftslogik in Triggern oder Stored Procedures.
- Schema nur über neue Migrationen in `internal/database/migrations/`. Gemergte Migrationen nie ändern.
- Logging mit `log/slog`, strukturierte Felder statt formatierter Strings. Fehler mit `fmt.Errorf("...: %w", err)` umhüllen. Cleanup-Fehler explizit behandeln (`defer func() { _ = x.Close() }()`).
- Neue Endpunkte unter `/api`, mit Test über `httptest`.

### Frontend

- Komponenten aus MUI verwenden, Styling über das Theme (`src/app/theme.ts`) und die `sx`-Prop. Kein eigenes CSS-Framework, keine eigenen Basiskomponenten, wenn MUI eine hat.
- Serverzustand nur über TanStack Query; API-Aufrufe über `src/api/`.
- Code nach Fachbereich in `src/features/<feature>/`, Tests daneben (`*.test.tsx`).
- TypeScript strict; kein `any`, kein `@ts-ignore` ohne Begründung.

## Grenzen

- Keine Secrets ins Repository; `.env` ist ignoriert, `.env.example` enthält nur lokale Platzhalter.
- Keine neuen Top-Level-Werkzeuge (Taskrunner, Workspace-Tools, ORMs, State-Libraries) ohne ADR.
- Fachlicher Rahmen und Grundsätze aus dem Pilot: [docs/fachlicher-umfang.md](docs/fachlicher-umfang.md). Insbesondere: Zahlungen und Bankvorgänge werden nie automatisiert, Mails entstehen nur als Entwurf.
