# Lokale Entwicklung

## Voraussetzungen

- Docker mit Compose v2 (Docker Desktop oder OrbStack)
- Für Tests, Linting und Codegenerierung außerhalb von Docker: Go (Version aus `backend/go.mod`), Node.js 24 und pnpm 11 (`npm install -g pnpm@11`)

## Starten

```bash
make up          # oder ohne Make: docker compose up --build
```

| Dienst | URL auf dem Host | Im Compose-Netz |
| --- | --- | --- |
| Frontend | http://localhost:15173 | `frontend:5173` |
| Backend | http://localhost:18080/api/health | `backend:8080` |
| PostgreSQL | `localhost:55432` (User/Passwort/DB: `ehrenamt`) | `db:5432` |

Die Ports sind nur auf `127.0.0.1` gebunden, also nicht aus dem Netzwerk erreichbar. Sie sind bewusst ungewöhnlich gewählt, damit sie nicht mit anderen lokalen Projekten (5432, 8080, 5173) kollidieren. Wer andere Ports möchte: `cp .env.example .env` und dort anpassen.

**Erste Anmeldung:** Bei leerer Datenbank öffnet die App die **Ersteinrichtung**. Dort legst du das erste Admin-Konto an. Danach unter „Bereiche & Ämter“ einen Verein oder Bezirk anlegen und unter „Konten“ weitere Personen. Neue Konten bekommen ein vorläufiges Passwort, das bei der ersten Anmeldung geändert werden muss.

**Demodaten:** `make seed` legt in einer leeren Datenbank drei Konten (`admin`, `zuarbeit`, `bezirk`, Passwort jeweils `<name>-passwort`), drei Bereiche und einige Ämter an. Der Seed läuft über die regulären Services, die Einträge erscheinen also auch im Protokoll. Ist die Datenbank nicht leer, bricht er ab; vorher `make reset` und `make up`. Die Konten und Daten stehen in `backend/internal/devseed/devseed.go`. Das Produktions-Image enthält den Seed nicht.

Beide Anwendungen laden Codeänderungen automatisch neu:

- **Backend:** `air` baut und startet neu, sobald sich eine `.go`- oder `.sql`-Datei ändert. Neue Migrationen werden dabei direkt angewendet.
- **Frontend:** Vite Hot Module Replacement.

Ändern sich Abhängigkeiten (`go.mod`, `package.json`), reicht ein Neustart des Dienstes: `docker compose restart backend` bzw. `frontend`. Das Frontend führt beim Start `pnpm install` aus.

## Befehle

| Befehl | Zweck |
| --- | --- |
| `make up` | Alles bauen und starten (Vordergrund, Logs im Terminal) |
| `make down` | Stoppen, Daten bleiben erhalten |
| `make logs` | Logs aller Dienste verfolgen |
| `make psql` | psql in der laufenden Datenbank |
| `make reset` | Stoppen und **alle lokalen Daten löschen** (Datenbank-Volume) |
| `make seed` | Demokonten, Bereiche und Ämter in eine leere Datenbank schreiben (nur Entwicklung) |
| `make gen` | Code aus OpenAPI und SQL neu erzeugen |
| `make test` | Backend-Tests (gegen Postgres) und Frontend-Tests |
| `make lint` | `go vet`, `gofmt`, ESLint, TypeScript |
| `make check` | Lint, Typecheck, Tests, Builds |
| `make ci` | `check` plus Prüfung auf veralteten generierten Code und Produktions-Images, wie die CI |

## Codegenerierung

Drei Dinge werden generiert und eingecheckt. Nie von Hand ändern:

| Quelle | Werkzeug | Ergebnis |
| --- | --- | --- |
| `backend/api/openapi.yaml` | `oapi-codegen` (als `go tool`) | `backend/internal/api/api.gen.go` |
| `backend/internal/store/queries/*.sql` + Migrationen | `sqlc` (Docker-Image) | `backend/internal/store/*.gen.go` |
| `backend/api/openapi.yaml` | `@hey-api/openapi-ts` | `frontend/src/api/gen/` |

Nach jeder Änderung an Spezifikation, Queries oder Migrationen: `make gen`. Die CI schlägt fehl, wenn generierter Code nicht zum Stand der Quellen passt.

## Tests

- **Backend:** Die Tests laufen gegen echtes PostgreSQL. Jeder Test bekommt eine eigene, frisch migrierte Datenbank, die danach gelöscht wird. `make test-backend` startet dafür den `db`-Container und setzt `TEST_DATABASE_URL`. Ohne diese Variable werden Datenbanktests übersprungen.
- **Frontend:** Vitest mit Testing Library, ohne Backend (`fetch` wird gemockt). `src/app/router.test.tsx` rendert die echte App mit dem echten Router.

## Ohne Docker entwickeln

Nur die Datenbank in Docker, Backend und Frontend nativ:

```bash
docker compose up -d db
cd backend && DATABASE_URL='postgres://ehrenamt:ehrenamt@localhost:55432/ehrenamt?sslmode=disable' \
  LOG_FORMAT=text COOKIE_SECURE=false go run ./cmd/server
cd frontend && pnpm install && pnpm dev     # http://localhost:5173, /api → localhost:8080
```

## Neue Migration anlegen

Dateien in `backend/internal/platform/database/migrations/` mit der nächsten fortlaufenden Nummer:

```
000003_create_tasks.up.sql
000003_create_tasks.down.sql
```

Danach `make gen`, damit sqlc das neue Schema kennt. Das Backend wendet Migrationen beim nächsten Start bzw. Hot Reload an. Bereits gemergte Migrationen nie ändern.

## Fehlersuche

- **`port is already allocated`** – ein anderer Prozess nutzt den Host-Port. Port in `.env` ändern.
- **Backend startet nicht, `apply migrations: … Dirty database`** – eine Migration ist halb fehlgeschlagen. Lokal am einfachsten `make reset` und neu starten.
- **Frontend zeigt „Backend: nicht erreichbar“** – `docker compose logs backend` prüfen; meist ein Kompilierfehler, den `air` im Log ausgibt.
- **Admin-Passwort vergessen (lokal)** – `make reset`, `make up`, dann `make seed` oder Ersteinrichtung neu durchlaufen.
