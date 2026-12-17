# 0011: Frontend-Routing mit TanStack Router

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Mit Anmeldung, Admin-Bereichen und mehreren Seiten braucht das Frontend ein Routing, das Zugriffsregeln vor dem Rendern prüfen kann.

## Entscheidung

- **TanStack Router** mit Routen im Code (`src/app/router.tsx`), deutschen Pfaden (`/anmelden`, `/bereiche`, …) und dem Query-Client im Router-Kontext.
- Eine Layout-Route `authed` lädt in `beforeLoad` das eigene Konto (`GET /api/auth/me`) und leitet um: zur Ersteinrichtung, zur Anmeldung oder zur Pflicht-Passwortänderung. Admin-Seiten haben ein zusätzliches `beforeLoad`.
- 401- und `password_change_required`-Antworten werden zentral im Query-Client behandelt und führen zur passenden Seite.

## Konsequenzen

- Typsichere Links und Parameter, gleiche Bibliotheksfamilie wie TanStack Query.
- Die Prüfungen im Frontend dienen nur der Bedienbarkeit. Durchgesetzt werden Berechtigungen im Backend.
- Bei vielen Seiten kann später auf dateibasierte Routen (Vite-Plugin) umgestellt werden.

## Verworfene Alternativen

- **React Router** – gleichwertig, aber ohne Typsicherheit für Suchparameter und ohne direkte Query-Integration.
