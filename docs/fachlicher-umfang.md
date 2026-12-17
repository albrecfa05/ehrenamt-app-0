# Fachlicher Umfang

Der Umfang orientiert sich am Pilot [`albrecfa05/ehrenamt-app`](https://github.com/albrecfa05/ehrenamt-app) (Node.js + SQLite, Tischtennis-Ehrenamt in Verein und Bezirk). Der Pilot hat gezeigt, was möglich und gewünscht ist; dieses Repository baut es sauber neu auf. Die Liste unten ist die Landkarte, keine Zusage für die Reihenfolge.

## Grundsätze aus dem Pilot

- Die App liefert **Entwürfe, Prüfungen und Übersichten**. Entscheidungen, Unterschriften und Zahlungen bleiben beim Amt.
- Zahlungen, Lastschriften, Bankvorgänge und Bestellungen sind **technisch gesperrt**. Mails entstehen nur als Entwurf.
- Regeln werden **im Backend** durchgesetzt, nicht nur in der Oberfläche.
- Das **Protokoll** ist nur anhängend (keine Änderung, keine Löschung).
- **Bereichstrennung:** Personen sehen nur die Bereiche (Vereine, Bezirk), denen sie zugeordnet sind.

## Fachbereiche

| Bereich | Inhalt im Pilot |
| --- | --- |
| Konten, Rollen, Bereiche | Admin und Zuarbeit; Bereiche (Vereine, Bezirk) mit Ämtern, Inhaber und Vertretung |
| Aufgaben | Frist, Verantwortliche, Status (inkl. „wartet auf Zulieferung“), Teilschritte, Kommentare, Zeiterfassung, Ideenspeicher |
| Vorgangsvorlagen | Wiederkehrende Abläufe mit Teilschritten, Anleitung und maximaler Automatisierungsstufe |
| Jahreskalender | Wiederkehrende Aufgaben je Amt mit Vorlauf; Monatskalender; ICS-Abo |
| Textvorlagen & Entwürfe | Vorlagen mit Variablen, versioniert; daraus erzeugte Entwürfe |
| Ablage | Dateien mit einheitlicher Benennung, Zuordnung zu Aufgaben, Volltextsuche |
| Eingang | Eingänge (Mail, Upload) als Aufgabenvorschläge, Prüfung auf verdächtige Inhalte |
| Automatisierungen | Regeln mit Stufenmodell, Freigabe durch Admin, Katalog zum Ein-/Ausschalten |
| Wissensbasis & Auskunft | Satzung, Ordnungen; Antworten nur mit Fundstelle |
| Spielbetrieb | Spielpläne (click-TT/nuLiga), Heimspieltage, Hallen-/Platzbuchung |
| Module | Vorstandsarbeit, Gemeinschaft, Öffentlichkeit, Newsletter/Jahrbuch |
| Protokoll | Unveränderliches Änderungsprotokoll, Verlauf je Aufgabe |
| Anbindungen | Microsoft 365 (Postfach, Kalender, Ablage), Jugendplaner, optional KI-Assistent |

Neue fachliche Entscheidungen, die den Umfang ändern, werden hier nachgetragen; technische Entscheidungen als ADR in [adr/](adr/).
