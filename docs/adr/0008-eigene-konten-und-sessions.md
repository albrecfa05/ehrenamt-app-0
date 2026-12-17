# 0008: Eigene Konten mit Passwort und Session-Cookie

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Die App braucht eine Anmeldung. Mittelfristig sollen sich Ehrenamtliche mit ihrem Microsoft-365-Konto (Entra ID) anmelden. Das steht aber noch nicht für alle Vereine zur Verfügung. Der Pilot nutzte eigene Konten mit Passwort.

## Entscheidung

- **Eigene Konten** mit Anmeldename und Passwort. Passwörter werden mit **Argon2id** gehasht (OWASP-Mindestparameter: 19 MiB, 2 Iterationen).
- **Sessions** als zufälliges 256-Bit-Token im Cookie `ehrenamt_session` (`HttpOnly`, `SameSite=Strict`, `Secure` außer lokal). In der Datenbank liegt nur der SHA-256-Hash. Laufzeit über `SESSION_TTL` (Standard 30 Tage).
- **Ersteinrichtung:** Solange kein Konto existiert, legt `POST /api/setup` das erste Admin-Konto an. Danach legen Admins weitere Konten mit einem **vorläufigen Passwort** an, das bei der ersten Anmeldung geändert werden muss. Bis dahin sperrt das Backend alle anderen Endpunkte.
- **Schutz vor Durchprobieren:** Nach 8 Fehlversuchen je Anmeldename oder 30 je IP innerhalb von 15 Minuten wird die Anmeldung abgelehnt (`429`).
- **CSRF:** `SameSite=Strict` und JSON-only-Endpunkte. Ein zusätzliches Token ist damit nicht nötig.
- Passwortwechsel beendet alle anderen Sessions. Deaktivieren oder Passwort-Reset beendet alle Sessions des Kontos.

## Konsequenzen

- Funktioniert ohne externe Abhängigkeiten, auch für Vereine ohne Microsoft 365.
- **Entra ID später:** wird als zusätzlicher Anmeldeweg (OIDC) ergänzt. Dafür kommt eine Tabelle für externe Identitäten dazu, die auf `users` verweist. Rollen, Bereiche und Sessions bleiben unverändert.
- Die Ersteinrichtung ist ohne Anmeldung erreichbar, solange keine Konten existieren. Beim Deployment muss das erste Konto deshalb sofort angelegt werden.
- Der IP-basierte Schutz nutzt die direkte Verbindungs-IP. Hinter einem Reverse Proxy muss der Proxy als vertrauenswürdig konfiguriert werden (Teil des Deployments).

## Verworfene Alternativen

- **Sofort Entra ID** – noch nicht überall verfügbar.
- **JWT im Local Storage** – lässt sich nicht serverseitig widerrufen und ist anfällig für XSS-Diebstahl.
- **Externer Identity Provider (Keycloak o. ä.)** – zusätzlicher Dienst für wenige Nutzer.
