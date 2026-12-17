# 0005: PostgreSQL als einzige Datenhaltung

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Der Pilot nutzte SQLite in einer Datei. Für den Betrieb auf einem Server mit mehreren Nutzern, Backups und späteren Auswertungen wollen wir eine vollwertige Datenbank, die überall als Managed Service verfügbar ist.

## Entscheidung

PostgreSQL (lokal `postgres:17`) ist die einzige Datenhaltung. Das Schema entsteht ausschließlich über Migrationen in `backend/internal/database/migrations/`. Bereits gemergte Migrationen werden nie geändert.

## Konsequenzen

- Transaktionen, Constraints, Volltextsuche (`tsvector`, deutsche Konfiguration) und JSONB stehen zur Verfügung.
- Lokale Entwicklung braucht einen laufenden Container – über Docker Compose erledigt.
- Dateien der Ablage gehören nicht in die Datenbank; dafür wird bei Bedarf ein eigener ADR (Dateisystem oder Object Storage) geschrieben.
