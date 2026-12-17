import { useCallback, useEffect, useState } from 'react';

export type Verein = { id: string; name: string; rolle: 'verwaltung' | 'mitarbeit' };
export type Ich = { konto: { id: string; name: string; anmeldename: string }; vereine: Verein[] };

export type Person = { id: string; vorname: string; nachname: string; minderjaehrig: boolean; gruppen: string | null };
export type Gruppe = { id: string; name: string; art: string; anzahl: number };
export type Zugehoerigkeit = { id: string; person_id: string; vorname: string; nachname: string; funktion: string; von: string };
export type Termin = {
  id: string; titel: string; art: string; beginn: string; ende: string | null;
  ort: string; notiz: string; gruppe_id: string | null; gruppe: string | null;
};
export type Aufgabe = {
  id: string; titel: string; beschreibung: string; status: Status; wartet_auf: string; frist: string | null;
  person_id: string | null; termin_id: string | null; erledigt_am: string | null; person: string | null; termin: string | null;
};
export type Status = 'offen' | 'in_arbeit' | 'wartet' | 'erledigt';

export class ApiFehler extends Error {
  status: number;
  constructor(text: string, status: number) {
    super(text);
    this.status = status;
  }
}

export const ABGEMELDET = 'vx:abgemeldet';

export async function api<T = unknown>(pfad: string, methode = 'GET', body?: unknown): Promise<T> {
  let antwort: Response;
  try {
    antwort = await fetch('/api' + pfad, {
      method: methode,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiFehler('Der Server ist nicht erreichbar.', 0);
  }
  const daten = await antwort.json().catch(() => null);
  if (!antwort.ok) {
    if (antwort.status === 401 && pfad !== '/anmelden' && pfad !== '/ich') window.dispatchEvent(new Event(ABGEMELDET));
    throw new ApiFehler(daten?.fehler ?? 'Auf dem Server ist ein Fehler aufgetreten.', antwort.status);
  }
  return daten as T;
}

export const fehlertext = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** Lädt Daten und lädt sie mit neu() nach. Antworten zu einem alten Pfad werden verworfen. */
export function useDaten<T>(pfad: string | null) {
  const [stand, setStand] = useState<{ pfad: string | null; daten?: T; fehler?: string }>({ pfad: null });
  const [lauf, setLauf] = useState(0);
  useEffect(() => {
    if (!pfad) return;
    let aktuell = true;
    api<T>(pfad).then(
      (daten) => aktuell && setStand({ pfad, daten }),
      (e) => aktuell && setStand({ pfad, fehler: fehlertext(e) }),
    );
    return () => { aktuell = false; };
  }, [pfad, lauf]);
  const neu = useCallback(() => setLauf((n) => n + 1), []);
  const passt = stand.pfad === pfad;
  return { daten: passt ? stand.daten : undefined, fehler: passt ? stand.fehler : undefined, neu };
}
