# Architektur

Stand: Grundgerüst. Fachliche Funktionen kommen noch dazu; diese Seite wird mit ihnen aktualisiert.

## Überblick

```mermaid
flowchart LR
    user([Ehrenamtliche im Browser])

    subgraph app[Ehrenamt-App]
        fe[Frontend<br/>React · TypeScript · MUI]
        be[Backend<br/>Go · Echo]
        db[(PostgreSQL)]
    end

    user -->|HTTPS| fe
    fe -->|"/api/* (JSON)"| be
    be -->|pgx| db
```

- **Frontend** – Single-Page-App. Spricht ausschließlich über `/api/*` mit dem Backend. Kein direkter Datenbankzugriff, keine Geschäftsregeln, die nicht auch im Backend geprüft werden.
- **Backend** – Ein Go-Binary. Hält alle Geschäftsregeln, Berechtigungen und Validierung. Führt beim Start die Datenbankmigrationen aus.
- **PostgreSQL** – einzige Datenhaltung. Schema nur über Migrationen.

Frontend und Backend erscheinen dem Browser unter **einem Origin**: lokal leitet der Vite-Dev-Server `/api` an das Backend weiter, in Produktion übernimmt das nginx im Frontend-Image (oder ein vorgeschalteter Reverse Proxy). Dadurch brauchen wir kein CORS und können später Cookies mit `SameSite=Strict` verwenden.

## Lokale Laufzeit

```mermaid
flowchart LR
    browser([Browser]) -->|localhost:15173| vite
    subgraph compose[docker compose]
        vite[frontend<br/>Vite Dev-Server<br/>Hot Reload]
        api[backend<br/>air<br/>Hot Reload]
        pg[(db<br/>postgres:17)]
    end
    vite -->|"/api → backend:8080"| api
    api -->|db:5432| pg
    dev([Code im Repo]) -.Bind-Mount.-> vite
    dev -.Bind-Mount.-> api
```

Details zu Ports, Befehlen und Fehlersuche: [lokale-entwicklung.md](lokale-entwicklung.md).

## Ablauf einer Anfrage

```mermaid
sequenceDiagram
    participant B as Browser
    participant F as Frontend (React Query)
    participant H as Backend: httpapi
    participant D as PostgreSQL
    B->>F: Seite öffnen
    F->>H: GET /api/health
    H->>D: Ping
    D-->>H: ok
    H-->>F: 200 {"status":"ok","database":"ok"}
    F-->>B: Status anzeigen
```

Jede Anfrage durchläuft im Backend die Middleware-Kette `Recover → RequestID → Request-Log` und landet dann im Handler.

## Backend (`backend/`)

```
backend/
  cmd/server/            Einstieg: Konfiguration, Logger, Migration, DB-Pool, HTTP-Server, Shutdown
  internal/config/       Konfiguration aus Umgebungsvariablen
  internal/database/     pgx-Pool und Migrationen (eingebettet per go:embed)
    migrations/          NNNNNN_name.up.sql / .down.sql
  internal/httpapi/      Echo-Server, Middleware, Routen unter /api
```

Regeln:

- `internal/httpapi` kennt HTTP, aber keine SQL-Details. Handler hängen von kleinen Interfaces ab (z. B. `Pinger`), damit sie ohne Datenbank testbar sind.
- Fachlogik bekommt eigene Pakete unter `internal/<fachgebiet>/` (z. B. `internal/tasks`). Sie definieren die Interfaces, die die Datenbankschicht erfüllt. Siehe [ADR-0003](adr/0003-go-backend.md).
- Migrationen sind unveränderlich, sobald sie auf `main` sind. Änderungen am Schema immer als neue Migration.

### Konfiguration

| Variable | Standard | Bedeutung |
| --- | --- | --- |
| `DATABASE_URL` | – (Pflicht) | `postgres://user:pass@host:5432/db?sslmode=disable` |
| `PORT` | `8080` | HTTP-Port |
| `LOG_FORMAT` | `json` | `json` (Produktion) oder `text` (lokal) |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

### HTTP-Schnittstelle

| Methode | Pfad | Antwort |
| --- | --- | --- |
| `GET` | `/api/health` | `200 {"status":"ok","database":"ok"}` oder `503 {"status":"degraded","database":"unreachable"}` |

## Frontend (`frontend/`)

```
frontend/src/
  main.tsx               Einstieg, Fonts, Provider
  app/                   App-Rahmen: Providers (React Query, MUI-Theme), Layout, Theme
  api/                   fetch-Wrapper für /api
  features/<feature>/    Komponenten, Hooks und Tests eines Fachbereichs
```

Regeln:

- UI-Komponenten kommen aus **MUI** ([ADR-0004](adr/0004-react-mui-frontend.md)). Eigene Komponenten nur, wenn MUI nichts Passendes hat. Farben, Abstände und Typografie über das Theme in `app/theme.ts`, nicht per Hand.
- Serverzustand läuft über **TanStack Query** (`useQuery`/`useMutation`); kein zweiter Cache in eigenem State.
- Ein Feature-Ordner enthält alles, was zu diesem Fachbereich gehört, inklusive Tests (`*.test.tsx`).

## Datenbank

Aktuell existiert nur die Baseline-Tabelle `app_info` (Schema-Kennung). Fachtabellen entstehen mit den ersten Features. Die Tabelle `schema_migrations` verwaltet golang-migrate.

## Offene Architekturthemen

- Authentifizierung und Rollen (Pilot: eigene Konten mit Passwort; siehe [fachlicher-umfang.md](fachlicher-umfang.md)).
- Deployment auf einen Server (Reverse Proxy mit HTTPS, Backups der Datenbank).
- API-Vertrag: OpenAPI-Spezifikation mit generiertem TS-Client, sobald es mehr als eine Handvoll Endpunkte gibt.
