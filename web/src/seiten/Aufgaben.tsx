import { useState } from 'react';
import { Box, Button, Checkbox, Paper, Snackbar, Stack, Tab, Tabs, Typography } from '@mui/material';
import Add from '@mui/icons-material/Add';
import { api, fehlertext, useDaten, type Aufgabe, type Person, type Status, type Termin } from '../api';
import { Auswahl, Feld, Formular, Geladen, Leer, Seite, StatusChip, useOptionen, useVerein } from '../bausteine';
import { STATUS, datum, heute, zeitpunkt } from '../texte';

export function Aufgaben() {
  const verein = useVerein();
  const daten = useDaten<Aufgabe[]>(verein.pfad + '/aufgaben');
  const [filter, setFilter] = useState<'offen' | 'wartet' | 'erledigt'>('offen');
  const [neu, setNeu] = useState(false);
  const passt = (a: Aufgabe) => (filter === 'offen' ? a.status !== 'erledigt' : a.status === filter);
  return (
    <Seite titel="Aufgaben" aktion={<Button variant="contained" startIcon={<Add />} onClick={() => setNeu(true)}>Neue Aufgabe</Button>}>
      <Geladen von={daten}>
        {(alle) => {
          const liste = alle.filter(passt);
          return (
            <>
              <Tabs value={filter} onChange={(_, w) => setFilter(w)} sx={{ mb: 2 }}>
                <Tab value="offen" label={`Nicht erledigt (${alle.filter((a) => a.status !== 'erledigt').length})`} />
                <Tab value="wartet" label={`Wartet (${alle.filter((a) => a.status === 'wartet').length})`} />
                <Tab value="erledigt" label="Erledigt" />
              </Tabs>
              {liste.length ? <AufgabenListe aufgaben={liste} onGeaendert={daten.neu} /> : <Leer>Hier ist gerade nichts.</Leer>}
            </>
          );
        }}
      </Geladen>
      {neu && <AufgabeDialog onZu={() => setNeu(false)} onFertig={daten.neu} />}
    </Seite>
  );
}

/** Liste mit Abhaken und Bearbeiten, auch für die Übersicht. */
export function AufgabenListe({ aufgaben, onGeaendert }: { aufgaben: Aufgabe[]; onGeaendert: () => void }) {
  const verein = useVerein();
  const [offen, setOffen] = useState<Aufgabe | null>(null);
  const [fehler, setFehler] = useState('');
  const abhaken = async (a: Aufgabe) => {
    try {
      await api(`${verein.pfad}/aufgaben/${a.id}`, 'PUT', eingabe({ ...a, status: a.status === 'erledigt' ? 'offen' : 'erledigt' }));
      onGeaendert();
    } catch (e) {
      setFehler(fehlertext(e));
    }
  };
  return (
    <Stack spacing={1}>
      {aufgaben.map((a) => {
        const zuSpaet = a.status !== 'erledigt' && !!a.frist && a.frist < heute();
        return (
          <Paper key={a.id} variant="outlined" sx={{ display: 'flex', alignItems: 'center', pr: 2 }}>
            <Checkbox checked={a.status === 'erledigt'} onChange={() => abhaken(a)} slotProps={{ input: { 'aria-label': `„${a.titel}“ erledigt` } }} />
            <Box component="button" type="button" onClick={() => setOffen(a)}
              sx={{ flexGrow: 1, minWidth: 0, textAlign: 'left', py: 1.5, border: 0, bgcolor: 'transparent', color: 'inherit', font: 'inherit', cursor: 'pointer' }}>
              <Typography sx={{ fontWeight: 700, textDecoration: a.status === 'erledigt' ? 'line-through' : 'none', overflowWrap: 'anywhere' }}>{a.titel}</Typography>
              <Typography variant="body2" color="text.secondary">
                {a.frist && <Box component="span" sx={{ color: zuSpaet ? 'error.main' : undefined, fontWeight: zuSpaet ? 700 : undefined }}>{zuSpaet ? 'überfällig seit ' : 'bis '}{datum(a.frist)}</Box>}
                {a.frist && ' · '}
                {[a.person ?? 'niemand zuständig', a.termin, a.wartet_auf && 'wartet auf: ' + a.wartet_auf].filter(Boolean).join(' · ')}
              </Typography>
            </Box>
            <StatusChip status={a.status} />
          </Paper>
        );
      })}
      {offen && <AufgabeDialog aufgabe={offen} onZu={() => setOffen(null)} onFertig={onGeaendert} />}
      <Snackbar open={!!fehler} autoHideDuration={6000} onClose={() => setFehler('')} message={fehler} />
    </Stack>
  );
}

const eingabe = (a: Aufgabe) => ({
  titel: a.titel, beschreibung: a.beschreibung, status: a.status, wartet_auf: a.wartet_auf,
  frist: a.frist ?? '', person_id: a.person_id ?? '', termin_id: a.termin_id ?? '',
});

function AufgabeDialog({ aufgabe, onZu, onFertig }: { aufgabe?: Aufgabe; onZu: () => void; onFertig: () => void }) {
  const verein = useVerein();
  const [w, setW] = useState(aufgabe ? eingabe(aufgabe) : { titel: '', beschreibung: '', status: 'offen' as Status, wartet_auf: '', frist: '', person_id: '', termin_id: '' });
  const setze = (feld: keyof typeof w) => (wert: string) => setW((alt) => ({ ...alt, [feld]: wert }));
  const personen = useOptionen<Person>('/personen', (p) => `${p.vorname} ${p.nachname}`);
  const termine = useOptionen<Termin>('/termine', (t) => `${t.titel} (${zeitpunkt(t.beginn)})`);
  const pfad = verein.pfad + '/aufgaben' + (aufgabe ? '/' + aufgabe.id : '');
  return (
    <Formular titel={aufgabe ? 'Aufgabe bearbeiten' : 'Neue Aufgabe'} onZu={onZu} onFertig={onFertig}
      speichern={() => api(pfad, aufgabe ? 'PUT' : 'POST', w)}
      loeschen={aufgabe && { frage: 'Diese Aufgabe wirklich löschen? Das lässt sich nicht rückgängig machen.', aktion: () => api(pfad, 'DELETE') }}>
      <Feld name="Titel" wert={w.titel} onWert={setze('titel')} pflicht fokus />
      <Feld name="Beschreibung" wert={w.beschreibung} onWert={setze('beschreibung')} mehrzeilig />
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
        <Auswahl name="Status" wert={w.status} onWert={setze('status')} optionen={STATUS} />
        <Feld name="Frist" wert={w.frist} onWert={setze('frist')} art="date" />
      </Stack>
      {w.status === 'wartet' && <Feld name="Wartet auf" wert={w.wartet_auf} onWert={setze('wartet_auf')} pflicht hilfe="Zum Beispiel: Rückmeldung der Halle" />}
      <Auswahl name="Zuständig" wert={w.person_id in personen ? w.person_id : ''} onWert={setze('person_id')} optionen={personen} leer="niemand" />
      <Auswahl name="Gehört zu Termin" wert={w.termin_id in termine ? w.termin_id : ''} onWert={setze('termin_id')} optionen={termine} leer="kein Termin" />
    </Formular>
  );
}
