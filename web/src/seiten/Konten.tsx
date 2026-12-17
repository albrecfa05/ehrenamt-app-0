import { useState } from 'react';
import { Button, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, ToggleButton, ToggleButtonGroup } from '@mui/material';
import Add from '@mui/icons-material/Add';
import { api, useDaten } from '../api';
import { Auswahl, Feld, Formular, Geladen, Seite, useVerein } from '../bausteine';
import { ROLLEN } from '../texte';

type Konto = { id: string; name: string; anmeldename: string; rolle: string };

export function Konten() {
  const verein = useVerein();
  const daten = useDaten<Konto[]>(verein.pfad + '/konten');
  const [dialog, setDialog] = useState<Konto | 'neu' | null>(null);
  return (
    <Seite titel="Zugänge" text="Wer sich anmelden darf. Mitglieder brauchen kein Konto."
      aktion={<Button variant="contained" startIcon={<Add />} onClick={() => setDialog('neu')}>Neuer Zugang</Button>}>
      <Geladen von={daten}>
        {(liste) => (
          <TableContainer component={Paper} variant="outlined">
            <Table>
              <TableHead><TableRow><TableCell>Name</TableCell><TableCell>Anmeldename</TableCell><TableCell>Rolle</TableCell><TableCell /></TableRow></TableHead>
              <TableBody>
                {liste.map((k) => (
                  <TableRow key={k.id} hover>
                    <TableCell>{k.name}</TableCell><TableCell>{k.anmeldename}</TableCell><TableCell>{ROLLEN[k.rolle]}</TableCell>
                    <TableCell align="right"><Button size="small" onClick={() => setDialog(k)} aria-label={`Zugang von ${k.name} bearbeiten`}>Bearbeiten</Button></TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Geladen>
      {dialog === 'neu' && <NeuDialog onZu={() => setDialog(null)} onFertig={daten.neu} />}
      {dialog && dialog !== 'neu' && <RolleDialog konto={dialog} onZu={() => setDialog(null)} onFertig={daten.neu} />}
    </Seite>
  );
}

const ROLLENHILFE = 'Verwaltung darf zusätzlich Zugänge vergeben, Personen und Gruppen löschen und das Protokoll sehen.';

function NeuDialog({ onZu, onFertig }: { onZu: () => void; onFertig: () => void }) {
  const verein = useVerein();
  const [vorhanden, setVorhanden] = useState(false);
  const [w, setW] = useState({ name: '', anmeldename: '', passwort: '', rolle: 'mitarbeit' });
  const setze = (feld: keyof typeof w) => (wert: string) => setW((alt) => ({ ...alt, [feld]: wert }));
  return (
    <Formular titel="Neuer Zugang" onZu={onZu} onFertig={onFertig} speichern={() => api(verein.pfad + '/konten', 'POST', vorhanden ? { ...w, name: '', passwort: '' } : w)}>
      <ToggleButtonGroup exclusive fullWidth size="small" value={vorhanden} onChange={(_, v) => v !== null && setVorhanden(v)}>
        <ToggleButton value={false}>Neues Konto</ToggleButton>
        <ToggleButton value={true}>Konto gibt es schon</ToggleButton>
      </ToggleButtonGroup>
      <Feld name="Anmeldename" wert={w.anmeldename} onWert={setze('anmeldename')} pflicht hilfe={vorhanden ? 'Zum Beispiel aus dem anderen Verein. Passwort und Name bleiben unverändert.' : undefined} />
      {!vorhanden && <Feld name="Name" wert={w.name} onWert={setze('name')} pflicht />}
      {!vorhanden && <Feld name="Passwort" wert={w.passwort} onWert={setze('passwort')} art="password" pflicht autoComplete="new-password" hilfe="Die Person kann es nach dem Anmelden selbst ändern." />}
      <Auswahl name="Rolle" wert={w.rolle} onWert={setze('rolle')} optionen={ROLLEN} />
      <span>{ROLLENHILFE}</span>
    </Formular>
  );
}

function RolleDialog({ konto, onZu, onFertig }: { konto: Konto; onZu: () => void; onFertig: () => void }) {
  const verein = useVerein();
  const [rolle, setRolle] = useState(konto.rolle);
  const pfad = `${verein.pfad}/konten/${konto.id}`;
  return (
    <Formular titel={`Zugang von ${konto.name}`} onZu={onZu} onFertig={onFertig} speichern={() => api(pfad, 'PUT', { rolle })}
      loeschen={{ frage: `${konto.name} den Zugang zu diesem Verein nehmen? In anderen Vereinen bleibt das Konto nutzbar.`, aktion: () => api(pfad, 'DELETE') }}>
      <Auswahl name="Rolle" wert={rolle} onWert={setRolle} optionen={ROLLEN} />
      <span>{ROLLENHILFE}</span>
    </Formular>
  );
}
