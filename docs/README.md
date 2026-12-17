# Dokumentation

Einstieg für Menschen und Agents. Regeln für die Arbeit im Repository stehen in [AGENTS.md](../AGENTS.md).

| Dokument | Inhalt |
| --- | --- |
| [architektur.md](architektur.md) | Systemüberblick, Diagramme, Aufbau von Backend und Frontend, Datenmodell, neues Fachpaket anlegen |
| [berechtigungen.md](berechtigungen.md) | Rollen, Berechtigungsmatrix, Schutzregeln |
| [../backend/api/openapi.yaml](../backend/api/openapi.yaml) | API-Vertrag |
| [lokale-entwicklung.md](lokale-entwicklung.md) | Starten, erste Anmeldung, Befehle, Codegenerierung, Tests, Fehlersuche |
| [fachlicher-umfang.md](fachlicher-umfang.md) | Fachbereiche und Grundsätze aus dem Pilot |
| [adr/](adr/README.md) | Architecture Decision Records: warum etwas so ist, wie es ist |

## Wann welches Dokument

- **Wie funktioniert X?** → in die passende Doku hier oder in `architektur.md`. Code-Kommentare nur für das *Warum* an einer nicht offensichtlichen Stelle.
- **Warum haben wir uns für X entschieden?** → neuer ADR.
- **Doku widerspricht dem Code?** → Der Code gilt. Doku im selben PR korrigieren.

Dokumente beschreiben den aktuellen Stand. Veraltetes wird gelöscht oder überschrieben, nicht mit „UPDATE:“ ergänzt – die Historie liegt in Git.
