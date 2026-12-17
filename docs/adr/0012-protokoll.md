# 0012: Unveränderliches Protokoll in derselben Transaktion

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Der Pilot führte ein unveränderliches Protokoll aller Änderungen. Es ist Nachweis gegenüber Vorstand und Mitgliedern und Grundlage für den Verlauf einzelner Vorgänge.

## Entscheidung

- Tabelle `audit_log` mit Zeitpunkt, handelnder Person (ID und Name zum Zeitpunkt der Handlung), Aktion (`user.created`, `office.updated`, …), betroffenem Objekt, Bereich, deutscher Zusammenfassung und Details als JSON (bei Änderungen `before`/`after`).
- Jede fachliche Änderung ruft `audit.Record` mit den Queries **derselben Transaktion** auf. Ohne Protokolleintrag gibt es keine Änderung.
- Datenbank-Trigger lehnen `UPDATE`, `DELETE` und `TRUNCATE` auf `audit_log` ab.
- Lesen über `GET /api/audit` (nur Admins), neueste zuerst, mit Cursor-Paginierung.

## Konsequenzen

- Das Protokoll kann nicht von der App selbst verfälscht werden. Ein Datenbank-Superuser könnte die Trigger entfernen. Wer das verhindern will, trennt beim Deployment Migrations- und App-Rolle.
- Neue Fachbereiche müssen `audit.Record` aufrufen. Reviews prüfen das, die Integrationstests decken die Kernfälle ab.
- Personenbezogene Daten in `details` bleiben dauerhaft gespeichert. Deshalb gehören dort nur Namen und Referenzen hinein, keine Kontaktdaten (Grundsatz aus dem Pilot).
