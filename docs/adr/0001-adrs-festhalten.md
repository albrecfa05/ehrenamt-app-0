# 0001: Architekturentscheidungen als ADRs festhalten

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Der Pilot hat gezeigt, was die App können soll. Beim Neuaufbau arbeiten mehrere Menschen und Coding-Agents am Code. Beide brauchen eine verlässliche Antwort auf „Warum ist das so?“, ohne die ursprünglichen Beteiligten fragen zu müssen.

## Entscheidung

Jede Entscheidung, die Struktur, Technologie oder übergreifende Konventionen betrifft, bekommt einen kurzen ADR in `docs/adr/`. Angenommene ADRs bleiben unverändert; Änderungen erfolgen über einen neuen ADR, der den alten ersetzt.

## Konsequenzen

- Entscheidungen sind nachvollziehbar und für Agents auffindbar.
- Etwas Schreibaufwand pro Entscheidung. ADRs bleiben deshalb kurz.
