import { useState } from 'react';
import { Button, Chip, Paper, Stack, Tab, Tabs, Typography } from '@mui/material';
import Add from '@mui/icons-material/Add';
import { api, useDaten, type Gruppe, type Termin } from '../api';
import { Auswahl, Feld, Formular, Geladen, Leer, Seite, useOptionen, useVerein } from '../bausteine';
import { TERMINARTEN, ausEingabe, fuerEingabe, zeitpunkt } from '../texte';

export function Termine() {
  const verein = useVerein();
  const daten = useDaten<Termin[]>(verein.pfad + '/termine');
  const [vergangen, setVergangen] = useState(false);
  const [dialog, setDialog] = useState<Termin | 'neu' | null>(null);
  return (
    <Seite titel="Termine" aktion={<Button variant="contained" startIcon={<Add />} onClick={() => setDialog('neu')}>Neuer Termin</Button>}>
      <Tabs value={vergangen ? 'vergangen' : 'kommend'} onChange={(_, w) => setVergangen(w === 'vergangen')} sx={{ mb: 2 }}>
        <Tab value="kommend" label="Kommende" />
        <Tab value="vergangen" label="Vergangene" />
      </Tabs>
      <Geladen von={daten}>
        {(alle) => {
          const liste = alle.filter((t) => (new Date(t.ende ?? t.beginn) < new Date()) === vergangen);
          if (vergangen) liste.reverse();
          if (!liste.length) return <Leer>{vergangen ? 'Keine vergangenen Termine.' : 'Keine kommenden Termine.'}</Leer>;
          return (
            <Stack spacing={1}>
              {liste.map((t) => (
                <Paper key={t.id} variant="outlined" component="button" type="button" onClick={() => setDialog(t)}
                  sx={{ p: 2, textAlign: 'left', font: 'inherit', color: 'inherit', cursor: 'pointer', display: 'flex', gap: 2, justifyContent: 'space-between', alignItems: 'center', width: '100%' }}>
                  <span>
                    <Typography sx={{ fontWeight: 700 }}>{t.titel}</Typography>
                    <Typography variant="body2" color="text.secondary">{[zeitpunkt(t.beginn) + ' Uhr', t.ort, t.gruppe].filter(Boolean).join(' · ')}</Typography>
                  </span>
                  <Chip size="small" label={TERMINARTEN[t.art]} />
                </Paper>
              ))}
            </Stack>
          );
        }}
      </Geladen>
      {dialog && <TerminDialog termin={dialog === 'neu' ? undefined : dialog} onZu={() => setDialog(null)} onFertig={daten.neu} />}
    </Seite>
  );
}

function TerminDialog({ termin, onZu, onFertig }: { termin?: Termin; onZu: () => void; onFertig: () => void }) {
  const verein = useVerein();
  const [w, setW] = useState({
    titel: termin?.titel ?? '', art: termin?.art ?? 'veranstaltung', beginn: fuerEingabe(termin?.beginn ?? null), ende: fuerEingabe(termin?.ende ?? null),
    ort: termin?.ort ?? '', notiz: termin?.notiz ?? '', gruppe_id: termin?.gruppe_id ?? '',
  });
  const setze = (feld: keyof typeof w) => (wert: string) => setW((alt) => ({ ...alt, [feld]: wert }));
  const gruppen = useOptionen<Gruppe>('/gruppen', (g) => g.name);
  const pfad = verein.pfad + '/termine' + (termin ? '/' + termin.id : '');
  return (
    <Formular titel={termin ? 'Termin bearbeiten' : 'Neuer Termin'} onZu={onZu} onFertig={onFertig}
      speichern={() => api(pfad, termin ? 'PUT' : 'POST', { ...w, beginn: ausEingabe(w.beginn), ende: ausEingabe(w.ende) })}
      loeschen={termin && { frage: 'Diesen Termin wirklich löschen? Zugehörige Aufgaben bleiben ohne Termin stehen.', aktion: () => api(pfad, 'DELETE') }}>
      <Feld name="Titel" wert={w.titel} onWert={setze('titel')} pflicht fokus />
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
        <Feld name="Beginn" wert={w.beginn} onWert={setze('beginn')} art="datetime-local" pflicht />
        <Feld name="Ende" wert={w.ende} onWert={setze('ende')} art="datetime-local" />
      </Stack>
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
        <Auswahl name="Art" wert={w.art} onWert={setze('art')} optionen={TERMINARTEN} />
        <Auswahl name="Gruppe" wert={w.gruppe_id in gruppen ? w.gruppe_id : ''} onWert={setze('gruppe_id')} optionen={gruppen} leer="keine" />
      </Stack>
      <Feld name="Ort" wert={w.ort} onWert={setze('ort')} />
      <Feld name="Notiz" wert={w.notiz} onWert={setze('notiz')} mehrzeilig />
    </Formular>
  );
}
