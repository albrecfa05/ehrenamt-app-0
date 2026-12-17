# 0009: API-Vertrag mit OpenAPI (spec-first)

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Frontend und Backend müssen sich auf Pfade, Felder und Fehler einigen. Handgeschriebene Typen auf beiden Seiten laufen auseinander.

## Entscheidung

- `backend/api/openapi.yaml` (OpenAPI 3.0.3) ist die **einzige Quelle** für die HTTP-Schnittstelle.
- **Backend:** `oapi-codegen` erzeugt Modelle und ein typisiertes „strict server“-Interface für Echo (`internal/api`). Jedes Fachpaket implementiert seine Operationen in `handler.go`; `internal/app` setzt sie zusammen.
- **Validierung an der Grenze:** Eine Middleware prüft jede Anfrage gegen die Spezifikation (Pflichtfelder, Längen, Muster, Enums) und erzwingt die `security`-Angaben (`sessionCookie`). Handler bekommen nur gültige Eingaben.
- **Frontend:** `@hey-api/openapi-ts` erzeugt Typen, SDK-Funktionen und TanStack-Query-Optionen (`src/api/gen`).
- **Fehlerformat** überall: `{"code": "...", "message": "..."}`. `code` ist stabil und maschinenlesbar, `message` ist deutsch und wird so angezeigt.
- Generierter Code wird eingecheckt und nie von Hand geändert. `make gen` erzeugt ihn neu, die CI prüft auf Abweichungen.

## Konsequenzen

- Eine Änderung an der API beginnt in der Spezifikation. Der Compiler zeigt dann auf beiden Seiten, was anzupassen ist.
- Fachliche Regeln (Berechtigungen, Eindeutigkeit, Beziehungen) prüft weiterhin die Fachlogik. Die Spezifikation deckt nur die Form der Daten ab.

## Verworfene Alternativen

- **Code-first** (Spezifikation aus Go-Code erzeugen) – bindet den Vertrag an Implementierungsdetails.
- **Handgeschriebener Client** – driftet auseinander.
