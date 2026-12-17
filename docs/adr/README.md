# Architecture Decision Records

Ein ADR hält eine Architekturentscheidung mit Kontext und Konsequenzen fest. Format siehe [0000-vorlage.md](0000-vorlage.md).

| Nr. | Entscheidung | Status |
| --- | --- | --- |
| [0001](0001-adrs-festhalten.md) | Architekturentscheidungen als ADRs festhalten | angenommen |
| [0002](0002-monorepo.md) | Monorepo mit `backend/`, `frontend/`, `docs/` | angenommen |
| [0003](0003-go-backend.md) | Backend in Go mit Echo, pgx, golang-migrate und slog | angenommen, teilweise ersetzt durch 0010 |
| [0004](0004-react-mui-frontend.md) | Frontend mit React, TypeScript, Vite und MUI | angenommen |
| [0005](0005-postgresql.md) | PostgreSQL als einzige Datenhaltung | angenommen |
| [0006](0006-docker-compose-lokal.md) | Lokale Entwicklung mit Docker Compose und Make | angenommen |
| [0007](0007-doku-statt-kommentare.md) | Wissen in die Doku, wenig Kommentare im Code | angenommen |
| [0008](0008-eigene-konten-und-sessions.md) | Eigene Konten mit Passwort und Session-Cookie | angenommen |
| [0009](0009-openapi-spec-first.md) | API-Vertrag mit OpenAPI (spec-first) | angenommen |
| [0010](0010-sqlc.md) | Datenbankzugriff mit sqlc | angenommen |
| [0011](0011-tanstack-router.md) | Frontend-Routing mit TanStack Router | angenommen |
| [0012](0012-protokoll.md) | Unveränderliches Protokoll in derselben Transaktion | angenommen |

## Ablauf

1. Nächste freie Nummer, Datei `NNNN-kurzer-titel.md` aus der Vorlage.
2. Im selben PR wie die Änderung, die die Entscheidung umsetzt (oder vorher, wenn sie diskutiert werden soll).
3. Angenommene ADRs werden nicht umgeschrieben. Eine geänderte Entscheidung ist ein neuer ADR; der alte bekommt den Status `ersetzt durch NNNN`.
