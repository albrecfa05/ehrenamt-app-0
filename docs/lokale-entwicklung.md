# Lokale Entwicklung

## Voraussetzungen

- Docker mit Compose v2 (Docker Desktop oder OrbStack)
- Für Tests und Linting außerhalb von Docker: Go (Version aus `backend/go.mod`), Node.js 24 und pnpm 11 (`npm install -g pnpm@11`)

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
| `make test` | Unit-Tests Backend und Frontend |
| `make lint` | `go vet`, `gofmt`, ESLint, TypeScript |
| `make check` | Lint, Typecheck, Tests, Builds |
| `make ci` | `check` plus Produktions-Images, wie die CI |

## Ohne Docker entwickeln

Nur die Datenbank in Docker, Backend und Frontend nativ:

```bash
docker compose up -d db
cd backend && DATABASE_URL='postgres://ehrenamt:ehrenamt@localhost:55432/ehrenamt?sslmode=disable' LOG_FORMAT=text go run ./cmd/server
cd frontend && pnpm install && pnpm dev     # http://localhost:5173, /api → localhost:8080
```

## Neue Migration anlegen

Dateien in `backend/internal/database/migrations/` mit der nächsten fortlaufenden Nummer:

```
000002_create_tasks.up.sql
000002_create_tasks.down.sql
```

Das Backend wendet sie beim nächsten Start (bzw. beim Hot Reload) an. Bereits gemergte Migrationen nie ändern.

## Fehlersuche

- **`port is already allocated`** – ein anderer Prozess nutzt den Host-Port. Port in `.env` ändern.
- **Backend startet nicht, `apply migrations: … Dirty database`** – eine Migration ist halb fehlgeschlagen. Lokal am einfachsten `make reset` und neu starten.
- **Frontend zeigt „Backend: nicht erreichbar“** – `docker compose logs backend` prüfen; meist ein Kompilierfehler, den `air` im Log ausgibt.
