import type { Status } from './api';

export const STATUS: Record<Status, string> = { offen: 'Offen', in_arbeit: 'In Arbeit', wartet: 'Wartet', erledigt: 'Erledigt' };
export const TERMINARTEN: Record<string, string> = { spiel: 'Spiel', training: 'Training', veranstaltung: 'Veranstaltung', sitzung: 'Sitzung', sonstiges: 'Sonstiges' };
export const GRUPPENARTEN: Record<string, string> = { mannschaft: 'Mannschaft', training: 'Trainingsgruppe', helferkreis: 'Helferkreis', gremium: 'Gremium', projekt: 'Projektteam' };
export const ROLLEN: Record<string, string> = { verwaltung: 'Verwaltung', mitarbeit: 'Mitarbeit' };

const zwei = (n: number) => String(n).padStart(2, '0');

/** Heutiges Datum in Ortszeit, wie es auch Fristen verwenden. */
export function heute() {
  const d = new Date();
  return `${d.getFullYear()}-${zwei(d.getMonth() + 1)}-${zwei(d.getDate())}`;
}

/** Datum ohne Uhrzeit (JJJJ-MM-TT) lesbar anzeigen. */
export const datum = (s: string) =>
  new Date(s + 'T00:00').toLocaleDateString('de-DE', { day: 'numeric', month: 'short', year: 'numeric' });

export const zeitpunkt = (s: string) =>
  new Date(s).toLocaleString('de-DE', { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });

/** UTC-Zeit für <input type="datetime-local"> in Ortszeit umrechnen … */
export function fuerEingabe(s: string | null) {
  if (!s) return '';
  const d = new Date(s);
  return `${d.getFullYear()}-${zwei(d.getMonth() + 1)}-${zwei(d.getDate())}T${zwei(d.getHours())}:${zwei(d.getMinutes())}`;
}

/** … und zurück in einen Zeitpunkt, den der Server versteht. */
export const ausEingabe = (s: string) => (s ? new Date(s).toISOString() : '');
