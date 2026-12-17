# Ehrenamt-App

Web-App, die die Ehrenamtsaufgaben aus Verein und Bezirk an einer Stelle bündelt: Aufgaben, wiederkehrende Abläufe, Vorlagen, Ablage und Protokoll. Neuaufbau des Pilots [`albrecfa05/ehrenamt-app`](https://github.com/albrecfa05/ehrenamt-app).

**Stand:** Fundament – Anmeldung, Konten, Bereiche und Ämter, Berechtigungen und ein unveränderliches Protokoll. Fachfunktionen (Aufgaben, Abläufe, Ablage …) folgen.

| Teil | Technik | Ordner |
| --- | --- | --- |
| Frontend | React, TypeScript, Vite, MUI | [`frontend/`](frontend/) |
| Backend | Go, Echo, pgx, sqlc, OpenAPI | [`backend/`](backend/) |
| Datenbank | PostgreSQL | Migrationen in [`backend/internal/platform/database/migrations/`](backend/internal/platform/database/migrations/) |
| Doku | Architektur, ADRs, Anleitungen | [`docs/`](docs/README.md) |

## Schnellstart

Voraussetzung: Docker mit Compose (Docker Desktop oder OrbStack).

```bash
git clone git@github.com:albrecfa05/ehrenamt-app-0.git
cd ehrenamt-app-0
make up        # ohne Make: docker compose up --build
```

Danach:

- App: http://localhost:15173
- API: http://localhost:18080/api/health
- PostgreSQL: `localhost:55432`, Benutzer/Passwort/Datenbank `ehrenamt`

Für feste Testkonten bei leerer Datenbank `make seed` ausführen (nur für die Entwicklung):

| Benutzer | Passwort | Rolle |
| --- | --- | --- |
| `admin` | `admin-passwort` | Admin |
| `zuarbeit` | `zuarbeit-passwort` | Zuarbeit (Musikverein Beispielstadt) |
| `bezirk` | `bezirk-passwort` | Zuarbeit (Bezirk Beispielland, Sportverein Beispieldorf) |

Ohne Seed führt die App beim ersten Aufruf durch die **Ersteinrichtung** (erstes Admin-Konto). Danach legst du unter „Bereiche & Ämter“ Vereine bzw. den Bezirk an und unter „Konten“ weitere Personen. Code in `backend/` und `frontend/` wird bei Änderungen automatisch neu geladen.

Stoppen mit `Strg+C` bzw. `make down`. Alle lokalen Daten löschen: `make reset`.

## Befehle

```bash
make help     # alle Befehle
make up       # starten
make down     # stoppen, Daten bleiben
make logs     # Logs verfolgen
make seed     # Demokonten und -bereiche anlegen (leere DB, nur Entwicklung)
make psql     # Datenbank-Shell
make reset    # stoppen und lokale Daten löschen
make gen      # Code aus OpenAPI-Spezifikation und SQL neu erzeugen
make test     # Tests (braucht Go und pnpm lokal, startet Postgres)
make check    # Lint, Typecheck, Tests, Builds
make ci       # check plus Produktions-Images, wie die CI
```

Ports anpassen: `cp .env.example .env` und Werte ändern. Entwicklung ohne Docker, Migrationen und Fehlersuche: [docs/lokale-entwicklung.md](docs/lokale-entwicklung.md).

## Weiterlesen

- [Architektur](docs/architektur.md) – Überblick mit Diagrammen, Aufbau von Backend und Frontend
- [Berechtigungen](docs/berechtigungen.md) – Rollen und wer was darf
- [API-Vertrag](backend/api/openapi.yaml)
- [Entscheidungen (ADRs)](docs/adr/README.md)
- [Fachlicher Umfang](docs/fachlicher-umfang.md)
- [AGENTS.md](AGENTS.md) – Regeln für die Arbeit im Repository (für Menschen und Coding-Agents)
