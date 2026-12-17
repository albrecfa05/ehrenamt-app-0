# 0006: Lokale Entwicklung mit Docker Compose und Make

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Neue Beteiligte (und Agents) sollen die App mit einem Befehl starten können, ohne Go, Node und Postgres in passenden Versionen installieren zu müssen.

## Entscheidung

- `docker-compose.yml` im Root startet `db`, `backend` und `frontend`. Funktionierende Standardwerte stehen direkt in der Compose-Datei; eine `.env` ist optional.
- Backend und Frontend laufen im Dev-Target ihrer Dockerfiles mit Bind-Mount und Hot Reload (`air` bzw. Vite).
- Host-Ports liegen bewusst abseits der Standardports (15173, 18080, 55432), damit parallel laufende Projekte nicht kollidieren.
- Ein `Makefile` bündelt die häufigen Befehle (`make up`, `make test`, `make check`). Make ist auf jedem Entwicklungsrechner vorhanden.
- Dieselben Dockerfiles haben ein `prod`-Target (Distroless-Binary bzw. nginx mit dem gebauten Frontend) als Grundlage für das spätere Deployment.

## Konsequenzen

- `make up` genügt zum Starten; Versionen von Go, Node und Postgres sind in den Images festgelegt.
- Tests und Linting laufen weiterhin nativ (schneller Feedback-Zyklus); dafür werden Go und pnpm lokal benötigt.

## Verworfene Alternativen

- **Taskfile (go-task)** – mächtiger, aber ein zusätzliches Werkzeug für wenige Befehle.
- **Nix/devenv** – zu viel Einstiegshürde für das Team.
