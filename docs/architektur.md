# Architektur

Stand: Fundament – Konten, Anmeldung, Bereiche, Ämter, Berechtigungen und Protokoll. Fachfunktionen (Aufgaben, Abläufe, Ablage …) bauen darauf auf.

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
    fe -->|"/api/* (JSON, Session-Cookie)"| be
    be -->|pgx / sqlc| db
```

- **Frontend** – Single-Page-App. Spricht ausschließlich über `/api/*` mit dem Backend. Zugriffsregeln im Frontend dienen nur der Bedienbarkeit.
- **Backend** – ein Go-Binary, ein „modularer Monolith“: jedes Fachgebiet ist ein eigenes Paket. Hält alle Geschäftsregeln, Berechtigungen und Validierung. Migriert die Datenbank beim Start.
- **PostgreSQL** – einzige Datenhaltung. Schema nur über Migrationen.
- **API-Vertrag** – [`backend/api/openapi.yaml`](../backend/api/openapi.yaml). Backend-Interfaces und Frontend-Client werden daraus generiert ([ADR-0009](adr/0009-openapi-spec-first.md)).

Frontend und Backend erscheinen dem Browser unter **einem Origin**: lokal leitet Vite `/api` an das Backend weiter, in Produktion das nginx im Frontend-Image oder ein vorgeschalteter Reverse Proxy. Dadurch kein CORS, und das Session-Cookie kann `SameSite=Strict` sein.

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

Details: [lokale-entwicklung.md](lokale-entwicklung.md).

## Ablauf einer Anfrage

```mermaid
sequenceDiagram
    participant B as Browser
    participant M as Middleware
    participant V as OpenAPI-Validator
    participant H as Handler (Fachpaket)
    participant S as Service (Fachpaket)
    participant D as PostgreSQL
    B->>M: PUT /api/areas/7 (Cookie)
    M->>D: Session-Token-Hash → Konto
    M->>M: Principal in den Kontext,<br/>Pflicht-Passwortwechsel prüfen
    M->>V: weiter
    V->>V: Schema + security prüfen<br/>(400 / 401)
    V->>H: gültige, typisierte Anfrage
    H->>S: Update(principal, id, input)
    S->>S: Berechtigung prüfen (403)
    S->>D: BEGIN · UPDATE areas · INSERT audit_log · COMMIT
    S-->>H: Ergebnis
    H-->>B: 200 JSON
```

Fehler aus allen Schichten landen im zentralen Error-Handler und werden zu `{"code","message"}` mit passendem Status (`invalid` 400, `unauthenticated` 401, `forbidden`/`password_change_required` 403, `not_found` 404, `conflict` 409, `rate_limited` 429).

## Backend (`backend/`)

```
backend/
  api/openapi.yaml          API-Vertrag (Quelle der Wahrheit)
  cmd/server/               Einstieg: Konfiguration, Migration, Pool, HTTP-Server
  cmd/seed/                 Demodaten für die lokale Entwicklung (make seed)
  internal/
    app/                    Verdrahtung: Services + Handler → ein http.Handler
    api/                    generiert (oapi-codegen): Modelle, Strict-Server-Interface
    store/                  generiert (sqlc): typisierte Queries; queries/*.sql von Hand
    platform/
      config/               Umgebungsvariablen
      database/             Pool, Migrationen (go:embed), InTx
      httpapi/              Echo, Middleware-Kette, Validator, Fehlerformat
    apperr/                 Fehler mit stabilem Code und deutscher Meldung
    access/                 Principal, Rollen, Bereichssichtbarkeit
    audit/                  Protokoll schreiben (in der Transaktion) und lesen
    auth/                   Passwörter, Sessions, Login, Ersteinrichtung, Middleware
    users/                  Kontoverwaltung (Admins)
    areas/                  Bereiche und Ämter
    system/                 Health-Check
    devseed/                Demokonten und -bereiche über die regulären Services
    testsupport/            frische Testdatenbank je Test
```

**Aufbau eines Fachpakets** (z. B. `areas`):

- `service.go` – Fachlogik. Erhält den `access.Principal`, prüft Berechtigungen, validiert fachlich, schreibt über `database.InTx` und `audit.Record`.
- `handler.go` – implementiert die generierten Operationen, übersetzt zwischen API-Typen und Service.
- SQL liegt in `internal/store/queries/<fachgebiet>.sql`.

**Ein neues Fachpaket anlegen:**

1. Endpunkte in `api/openapi.yaml` beschreiben.
2. Migration in `internal/platform/database/migrations/` und Queries in `internal/store/queries/` ergänzen.
3. `make gen`.
4. Paket `internal/<fachgebiet>/` mit `service.go` und `handler.go`; Handler in `internal/app/app.go` einbetten.
5. Integrationstest in `internal/app/app_test.go` (oder im Paket) gegen die echte Datenbank, inklusive Berechtigungsfällen.
6. Diese Seite und ggf. [berechtigungen.md](berechtigungen.md) aktualisieren.

### Konfiguration

| Variable | Standard | Bedeutung |
| --- | --- | --- |
| `DATABASE_URL` | – (Pflicht) | `postgres://user:pass@host:5432/db?sslmode=disable` |
| `PORT` | `8080` | HTTP-Port |
| `LOG_FORMAT` | `json` | `json` (Produktion) oder `text` (lokal) |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `SESSION_TTL` | `720h` | Gültigkeit einer Anmeldung |
| `COOKIE_SECURE` | `true` | `false` nur lokal ohne HTTPS |

## Datenmodell

```mermaid
erDiagram
    users ||--o{ sessions : "hat"
    users ||--o{ user_areas : "ist zugeordnet"
    areas ||--o{ user_areas : ""
    areas ||--o{ offices : "hat"
    users |o--o{ offices : "Inhaber / Vertretung"
    users |o--o{ audit_log : "handelt"
    areas |o--o{ audit_log : "betrifft"

    users {
        bigint id PK
        text username UK "klein geschrieben"
        text display_name
        text password_hash "argon2id"
        text role "admin | contributor"
        bool active
        bool must_change_password
    }
    sessions {
        bytea token_hash PK "sha256"
        bigint user_id FK
        timestamptz expires_at
    }
    areas {
        bigint id PK
        text name UK
        text kind "club | district"
        bool active
    }
    offices {
        bigint id PK
        bigint area_id FK
        text name "eindeutig je Bereich"
        bigint holder_id FK
        bigint deputy_id FK
    }
    audit_log {
        bigint id PK
        timestamptz occurred_at
        bigint actor_id FK
        text action
        text entity_type
        bigint entity_id
        bigint area_id FK
        text summary
        jsonb details
    }
```

Dazu `login_failures` (Fehlversuche für die Anmeldesperre) und `schema_migrations` (golang-migrate). `audit_log` ist per Trigger nur anhängend ([ADR-0012](adr/0012-protokoll.md)). Konten werden nie gelöscht, nur deaktiviert.

## Frontend (`frontend/`)

```
frontend/src/
  main.tsx                  Query-Client, Router, zentrale Behandlung von 401 / Passwortwechsel
  app/
    router.tsx              Routen, Auth-Gating in beforeLoad
    AppShell.tsx            AppBar, Navigation (Drawer), Benutzermenü
    Providers.tsx, theme.ts
  api/
    gen/                    generiert (hey-api): Typen, SDK, TanStack-Query-Optionen
    errors.ts               Fehlercodes und Meldungen
  features/<feature>/       Seiten, Dialoge, Hooks und Tests eines Fachbereichs
  shared/                   wirklich geteilte UI-Bausteine und Formatierung
```

| Pfad | Seite | Zugriff |
| --- | --- | --- |
| `/einrichtung` | Ersteinrichtung | nur solange kein Konto existiert |
| `/anmelden` | Anmeldung | ohne Anmeldung |
| `/` | Start: eigene Bereiche, Systemstatus | angemeldet |
| `/bereiche` | Bereiche & Ämter | angemeldet (Bearbeiten: Admin) |
| `/passwort` | Passwort ändern (Pflicht bei vorläufigem Passwort) | angemeldet |
| `/konten` | Konten | Admin |
| `/protokoll` | Protokoll | Admin |

Regeln:

- UI-Komponenten aus **MUI**, Anpassungen über `app/theme.ts` ([ADR-0004](adr/0004-react-mui-frontend.md)).
- Serverzustand über die generierten TanStack-Query-Optionen (`listAreasOptions()`, `createAreaMutation()` …). Nach Mutationen die betroffenen Query-Keys invalidieren.
- Das eigene Konto liegt unter dem Query-Key `["me"]` und wird bei Anmeldung, Abmeldung und Konto-/Bereichsänderungen aktualisiert.

## Offene Architekturthemen

- Deployment auf einen Server: Reverse Proxy mit HTTPS, vertrauenswürdige Proxy-IP für die Anmeldesperre, getrennte Migrations- und App-Rolle, Backups.
- Anmeldung über Microsoft 365 / Entra ID als zusätzlicher Weg ([ADR-0008](adr/0008-eigene-konten-und-sessions.md)).
- Code-Splitting im Frontend, sobald mehr Seiten dazukommen (aktuell ein Bundle von ca. 700 kB, 220 kB gzip).
