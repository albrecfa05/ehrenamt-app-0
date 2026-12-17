# Berechtigungen

Durchgesetzt im Backend (`internal/access` und die Services der Fachpakete). Das Frontend blendet nur aus, was ohnehin abgelehnt würde.

## Rollen

| Rolle | Code | Sieht | Darf |
| --- | --- | --- | --- |
| Admin | `admin` | alle Bereiche, auch inaktive | alles: Konten, Bereiche, Ämter, Protokoll |
| Zuarbeit | `contributor` | nur zugeordnete, aktive Bereiche | lesen in diesen Bereichen; Fachfunktionen folgen |

Ein Konto mit vorläufigem Passwort darf nur `GET /api/auth/me`, `PUT /api/auth/password` und `POST /api/auth/logout` aufrufen, bis es ein eigenes Passwort gesetzt hat.

## Matrix (Stand Fundament)

| Aktion | Admin | Zuarbeit | Ohne Anmeldung |
| --- | --- | --- | --- |
| Ersteinrichtung (`POST /api/setup`) | – | – | nur solange kein Konto existiert |
| Anmelden, Abmelden, eigenes Passwort ändern | ✓ | ✓ | Anmelden |
| Eigenes Konto und sichtbare Bereiche (`/api/auth/me`) | ✓ | ✓ | – |
| Bereiche auflisten | alle | zugeordnete aktive | – |
| Bereich anlegen, ändern, (de)aktivieren | ✓ | – | – |
| Ämter eines Bereichs lesen | ✓ | nur in zugeordneten Bereichen | – |
| Ämter anlegen, ändern, löschen | ✓ | – | – |
| Konten auflisten, anlegen, ändern, Passwort zurücksetzen | ✓ | – | – |
| Protokoll lesen | ✓ | – | – |

## Regeln

- Es muss immer mindestens ein aktives Admin-Konto geben. Das letzte Admin-Konto kann weder herabgestuft noch deaktiviert werden.
- Niemand kann das eigene Konto deaktivieren.
- Inhaber und Vertretung eines Amts müssen aktive Konten und verschiedene Personen sein.
- Ein deaktivierter Bereich verschwindet für Zuarbeitende sofort; Admins sehen ihn weiter und können ihn reaktivieren.

## Offen für die nächsten Fachbereiche

Aus dem Pilot zu übernehmen und vor der Umsetzung zu bestätigen:

- **Aufgaben:** Zuarbeitende bearbeiten nur Aufgaben, die sie verantworten, vertreten oder angelegt haben. Kommentare und Dateien dürfen sie auch zu anderen Aufgaben ihrer Bereiche beisteuern.
- **Bereichsübergreifende Inhalte:** Vorlagen und Wissensbasis ohne Bereich sind für alle sichtbar, aber nur von Admins änderbar.
- **Verlauf:** Der Verlauf einer Aufgabe (Ausschnitt aus dem Protokoll) ist für alle sichtbar, die die Aufgabe sehen.
