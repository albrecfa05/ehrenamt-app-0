# VereinXeins – die App fürs Ehrenamt

Neue Version, bewusst klein: Anmeldung, Personen, Gruppen, Termine, Aufgaben und ein Protokoll.
Eine App kann mehrere Vereine führen, ihre Daten bleiben streng getrennt.

| Teil | Technik |
|---|---|
| Backend | Go, Standardbibliothek (`net/http`), JSON-Schnittstelle unter `/api` |
| Frontend | React, TypeScript, MUI, gebaut mit Vite |
| Datenablage | SQLite-Datei im Ordner `data/`, tägliche Sicherung |

Gebaut entsteht **ein einziges Programm**, in dem die Oberfläche schon enthalten ist.

## Starten

Nötig sind [Go](https://go.dev/dl/) ab 1.27.5 und [Node.js](https://nodejs.org) ab 22.12.

```powershell
cd web
npm install
npm run build
cd ..
go build -o vereinxeins.exe .
.\vereinxeins.exe
```

Danach <http://localhost:8080> öffnen. Beim ersten Start werden die Vereine und das erste Konto angelegt.

### Beim Entwickeln

Zwei Fenster: `go run .` und im Ordner `web` `npm run dev`. Dann <http://localhost:5173> öffnen;
Änderungen an der Oberfläche erscheinen sofort.

### Prüfen

```powershell
go vet ./...
go test ./...
```

`npm run build` prüft auch die TypeScript-Typen.

## Einstellungen

Als Umgebungsvariablen:

| Name | Vorgabe | Bedeutung |
|---|---|---|
| `DATEN_ORDNER` | `data` | Ort der Datenbank und der Sicherungen |
| `HOST` | `127.0.0.1` | Mit `0.0.0.0` auch von anderen Geräten erreichbar |
| `PORT` | `8080` | |
| `EINRICHTUNGS_CODE` | – | Schützt die Ersteinrichtung. Pflicht, wenn die App beim ersten Start im Netz erreichbar ist |
| `SICHERES_COOKIE` | – | `1`, sobald die App über HTTPS läuft |

## Aufbau

```
main.go                    Start, Einstellungen, tägliche Sicherung
internal/ablage            Datenbank öffnen, Migrationen, Sicherung
internal/ablage/migrationen  Tabellen als SQL, der Reihe nach nummeriert
internal/api               Schnittstelle, Anmeldung, Rechte, Tests
web/src                    Oberfläche, je Seite eine Datei unter seiten/
```

Eine bestehende Migration nie ändern, sondern eine neue Datei mit der nächsten Nummer anlegen.

## Regeln für Daten

- **So wenig wie möglich:** Von Personen werden nur Name und „minderjährig“ gespeichert. Keine Kontaktdaten, kein Geburtsdatum, keine Bankdaten.
- **Jeder Datensatz gehört zu genau einem Verein.** Die Datenbank selbst verhindert Verweise auf einen anderen Verein.
- **Konto ist nicht Person:** Ein Konto meldet sich an, eine Person kommt in Listen vor. Mitglieder brauchen kein Konto.
- **Das Protokoll ist nicht veränderbar.** Es enthält keine Namen von Personen, damit diese wirklich gelöscht werden können.
- **Gruppenzugehörigkeiten werden beendet, nicht gelöscht**, damit „wer war wann dabei“ nachvollziehbar bleibt.

| Rolle | Darf |
|---|---|
| Mitarbeit | Personen, Gruppen, Termine und Aufgaben ansehen, anlegen und ändern; Termine und Aufgaben löschen |
| Verwaltung | zusätzlich Personen und Gruppen löschen, Zugänge vergeben, Protokoll ansehen |

## Sicherung

Das Programm legt täglich eine vollständige Kopie unter `data/sicherungen/JJJJ-MM-TT.sqlite` ab und behält die letzten 14.
Gelöschte Personen stehen dort also noch bis zu 14 Tage. Die Kopien liegen auf demselben Rechner; im echten Betrieb müssen sie zusätzlich woanders hin.

Zurückspielen: Programm beenden, im Datenordner `vereinxeins.sqlite` samt `-wal` und `-shm` beiseitelegen, die gewünschte Sicherung als `vereinxeins.sqlite` hineinkopieren, Programm starten.

Der Ordner `data/` enthält echte Daten und gehört nie ins Repository.

## Bewusst noch nicht dabei

- Prozesse und Vorlagen (z. B. Veranstaltung planen) – der erste kommt, wenn das Grundgerüst steht
- Passwort-Regeln: in der Testphase genügt ein beliebiges Passwort. **Vor echten Daten nachholen.**
- „Passwort vergessen“ und E-Mails
- Anmeldung über den gemeinsamen Konto-Dienst
- PostgreSQL; das SQL ist so gehalten, dass ein Umstieg später machbar ist
