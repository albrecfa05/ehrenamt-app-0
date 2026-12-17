# 0007: Wissen in die Doku, wenig Kommentare im Code

- **Status:** angenommen
- **Datum:** 2026-12-17

## Kontext

Lange Kommentarblöcke veralten unbemerkt, erzählen oft Änderungsgeschichte und wiederholen, was der Code ohnehin sagt. Gleichzeitig brauchen Menschen und Agents einen Ort, an dem Zusammenhänge erklärt sind.

## Entscheidung

- Code ist so geschrieben, dass er ohne Kommentar verständlich ist: sprechende Namen, kleine Funktionen.
- Kommentare nur für das **Warum** an nicht offensichtlichen Stellen (z. B. ein Workaround oder eine fachliche Regel mit Quelle). Keine Kommentare, die das *Was* beschreiben, keine Ticketnummern, keine Änderungshistorie.
- Zusammenhänge, Abläufe und Begründungen stehen in `docs/` (Architektur, Anleitungen) oder als ADR.
- Wer Verhalten ändert, aktualisiert die betroffene Doku im selben PR.

## Konsequenzen

- Doku muss gepflegt werden, sonst verliert sie ihren Wert. Reviews prüfen deshalb auch die Doku.
- Agents finden Zusammenhänge über `docs/README.md` statt verstreut im Code.
