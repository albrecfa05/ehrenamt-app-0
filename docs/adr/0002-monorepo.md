# 0002: Monorepo mit `backend/`, `frontend/`, `docs/`

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Frontend und Backend entwickeln sich gemeinsam: Fast jedes Feature ändert API und Oberfläche zugleich. Das Team ist klein. Im Pilot lag alles in einem Node-Projekt ohne klare Trennung.

## Entscheidung

Ein Repository mit drei Top-Level-Bereichen:

- `backend/` – ein Go-Modul
- `frontend/` – ein pnpm-Projekt
- `docs/` – Architektur, ADRs, Anleitungen

Dazu im Root nur, was alle betrifft: `docker-compose.yml`, `Makefile`, `AGENTS.md`, `README.md`, CI.

## Konsequenzen

- Ein PR kann API und UI gemeinsam ändern; Doku liegt direkt daneben.
- Kein Workspace-Tooling (`go.work`, pnpm-Workspaces) nötig, solange es nur ein Backend und ein Frontend gibt. Kommt ein zweiter Dienst oder geteilte Pakete dazu, wird das per neuem ADR eingeführt.

## Verworfene Alternativen

- **Getrennte Repositories** – mehr Abstimmungsaufwand bei jedem Feature, ohne Nutzen bei dieser Teamgröße.
- **`services/<name>/` + `apps/<name>/` + `pkg/`** wie in größeren Monorepos – lohnt sich erst bei mehreren Diensten.
