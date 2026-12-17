import { useState } from 'react';
import { Button, Checkbox, Chip, FormControlLabel, Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField } from '@mui/material';
import Add from '@mui/icons-material/Add';
import { api, useDaten, type Person } from '../api';
import { Feld, Formular, Geladen, Leer, Seite, useVerein } from '../bausteine';

export function Personen() {
  const verein = useVerein();
  const daten = useDaten<Person[]>(verein.pfad + '/personen');
  const [suche, setSuche] = useState('');
  const [dialog, setDialog] = useState<Person | 'neu' | null>(null);
  const passt = (p: Person) => `${p.vorname} ${p.nachname} ${p.gruppen ?? ''}`.toLowerCase().includes(suche.trim().toLowerCase());
  return (
    <Seite titel="Personen" text="Gespeichert wird nur der Name, keine Kontaktdaten und kein Geburtsdatum."
      aktion={<Button variant="contained" startIcon={<Add />} onClick={() => setDialog('neu')}>Neue Person</Button>}>
      <TextField size="small" type="search" label="Suchen" value={suche} onChange={(e) => setSuche(e.target.value)} sx={{ mb: 2, width: { xs: '100%', sm: 320 } }} />
      <Geladen von={daten}>
        {(alle) => {
          const liste = alle.filter(passt);
          if (!liste.length) return <Leer>{alle.length ? 'Niemand gefunden.' : 'Noch keine Personen angelegt.'}</Leer>;
          return (
            <TableContainer component={Paper} variant="outlined">
              <Table>
                <TableHead><TableRow><TableCell>Name</TableCell><TableCell>Gruppen</TableCell><TableCell /></TableRow></TableHead>
                <TableBody>
                  {liste.map((p) => (
                    <TableRow key={p.id} hover>
                      <TableCell>{p.nachname}, {p.vorname} {p.minderjaehrig && <Chip size="small" label="minderjährig" sx={{ ml: 1 }} />}</TableCell>
                      <TableCell>{p.gruppen ?? '–'}</TableCell>
                      <TableCell align="right"><Button size="small" onClick={() => setDialog(p)} aria-label={`${p.vorname} ${p.nachname} bearbeiten`}>Bearbeiten</Button></TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          );
        }}
      </Geladen>
      {dialog && <PersonDialog person={dialog === 'neu' ? undefined : dialog} onZu={() => setDialog(null)} onFertig={daten.neu} />}
    </Seite>
  );
}

function PersonDialog({ person, onZu, onFertig }: { person?: Person; onZu: () => void; onFertig: () => void }) {
  const verein = useVerein();
  const [vorname, setVorname] = useState(person?.vorname ?? '');
  const [nachname, setNachname] = useState(person?.nachname ?? '');
  const [minderjaehrig, setMinderjaehrig] = useState(person?.minderjaehrig ?? false);
  const pfad = verein.pfad + '/personen' + (person ? '/' + person.id : '');
  return (
    <Formular titel={person ? 'Person bearbeiten' : 'Neue Person'} onZu={onZu} onFertig={onFertig}
      speichern={() => api(pfad, person ? 'PUT' : 'POST', { vorname, nachname, minderjaehrig })}
      loeschen={person && verein.verwaltung ? { frage: 'Diese Person endgültig löschen? Auch ihre Gruppenzugehörigkeiten werden entfernt, Aufgaben bleiben ohne Zuständigkeit stehen.', aktion: () => api(pfad, 'DELETE') } : undefined}>
      <Feld name="Vorname" wert={vorname} onWert={setVorname} pflicht fokus />
      <Feld name="Nachname" wert={nachname} onWert={setNachname} pflicht />
      <FormControlLabel control={<Checkbox checked={minderjaehrig} onChange={(e) => setMinderjaehrig(e.target.checked)} />} label="Minderjährig" />
    </Formular>
  );
}
