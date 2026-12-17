import { useState } from 'react';
import { Alert, Box, Button, Dialog, DialogActions, DialogContent, DialogTitle, IconButton, List, ListItem, ListItemText, Paper, Stack, Typography } from '@mui/material';
import Add from '@mui/icons-material/Add';
import Close from '@mui/icons-material/Close';
import { api, fehlertext, useDaten, type Gruppe, type Person, type Zugehoerigkeit } from '../api';
import { Auswahl, Feld, Formular, Geladen, Leer, Seite, useOptionen, useVerein } from '../bausteine';
import { GRUPPENARTEN, datum } from '../texte';

export function Gruppen() {
  const verein = useVerein();
  const daten = useDaten<Gruppe[]>(verein.pfad + '/gruppen');
  const [dialog, setDialog] = useState<Gruppe | 'neu' | null>(null);
  const [personen, setPersonen] = useState<Gruppe | null>(null);
  return (
    <Seite titel="Gruppen" text="Mannschaften, Helferkreise, Gremien und Projektteams."
      aktion={<Button variant="contained" startIcon={<Add />} onClick={() => setDialog('neu')}>Neue Gruppe</Button>}>
      <Geladen von={daten}>
        {(liste) => liste.length ? (
          <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))' }}>
            {liste.map((g) => (
              <Paper key={g.id} variant="outlined" sx={{ p: 2 }}>
                <Typography variant="h6" component="h2">{g.name}</Typography>
                <Typography variant="body2" color="text.secondary">{GRUPPENARTEN[g.art]} · {g.anzahl} {g.anzahl === 1 ? 'Person' : 'Personen'}</Typography>
                <Stack direction="row" spacing={1} sx={{ mt: 1.5 }}>
                  <Button size="small" variant="outlined" onClick={() => setPersonen(g)}>Personen</Button>
                  <Button size="small" onClick={() => setDialog(g)} aria-label={`${g.name} bearbeiten`}>Bearbeiten</Button>
                </Stack>
              </Paper>
            ))}
          </Box>
        ) : <Leer>Noch keine Gruppen angelegt.</Leer>}
      </Geladen>
      {dialog && <GruppeDialog gruppe={dialog === 'neu' ? undefined : dialog} onZu={() => setDialog(null)} onFertig={daten.neu} />}
      {personen && <PersonenDialog gruppe={personen} onZu={() => setPersonen(null)} onGeaendert={daten.neu} />}
    </Seite>
  );
}

function GruppeDialog({ gruppe, onZu, onFertig }: { gruppe?: Gruppe; onZu: () => void; onFertig: () => void }) {
  const verein = useVerein();
  const [name, setName] = useState(gruppe?.name ?? '');
  const [art, setArt] = useState(gruppe?.art ?? 'mannschaft');
  const pfad = verein.pfad + '/gruppen' + (gruppe ? '/' + gruppe.id : '');
  return (
    <Formular titel={gruppe ? 'Gruppe bearbeiten' : 'Neue Gruppe'} onZu={onZu} onFertig={onFertig}
      speichern={() => api(pfad, gruppe ? 'PUT' : 'POST', { name, art })}
      loeschen={gruppe && verein.verwaltung ? { frage: 'Diese Gruppe samt ihrer Zugehörigkeiten löschen? Die Personen selbst bleiben erhalten.', aktion: () => api(pfad, 'DELETE') } : undefined}>
      <Feld name="Name" wert={name} onWert={setName} pflicht fokus />
      <Auswahl name="Art" wert={art} onWert={setArt} optionen={GRUPPENARTEN} />
    </Formular>
  );
}

function PersonenDialog({ gruppe, onZu, onGeaendert }: { gruppe: Gruppe; onZu: () => void; onGeaendert: () => void }) {
  const verein = useVerein();
  const daten = useDaten<Zugehoerigkeit[]>(`${verein.pfad}/gruppen/${gruppe.id}/personen`);
  const alle = useOptionen<Person>('/personen', (p) => `${p.vorname} ${p.nachname}`);
  const [person, setPerson] = useState('');
  const [funktion, setFunktion] = useState('');
  const [fehler, setFehler] = useState('');
  const drin = new Set(daten.daten?.map((z) => z.person_id));
  const frei = Object.fromEntries(Object.entries(alle).filter(([id]) => !drin.has(id)));

  const ausfuehren = async (aktion: Promise<unknown>) => {
    setFehler('');
    try {
      await aktion;
      setPerson('');
      setFunktion('');
      daten.neu();
      onGeaendert();
    } catch (e) {
      setFehler(fehlertext(e));
    }
  };
  return (
    <Dialog open onClose={onZu} fullWidth maxWidth="sm">
      <DialogTitle>{gruppe.name}</DialogTitle>
      <DialogContent>
        <Geladen von={daten}>
          {(liste) => liste.length ? (
            <List dense>
              {liste.map((z) => (
                <ListItem key={z.id} disableGutters secondaryAction={
                  <IconButton edge="end" aria-label={`${z.vorname} ${z.nachname} aus der Gruppe nehmen`} onClick={() => ausfuehren(api(`${verein.pfad}/zugehoerigkeiten/${z.id}/beenden`, 'POST'))}><Close /></IconButton>}>
                  <ListItemText primary={`${z.vorname} ${z.nachname}`} secondary={[z.funktion, 'seit ' + datum(z.von)].filter(Boolean).join(' · ')} />
                </ListItem>
              ))}
            </List>
          ) : <Leer>Noch niemand in dieser Gruppe.</Leer>}
        </Geladen>
        <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ mt: 3, alignItems: { sm: 'center' } }}>
          <Auswahl name="Person" wert={person in frei ? person : ''} onWert={setPerson} optionen={frei} leer="auswählen" />
          <Feld name="Funktion" wert={funktion} onWert={setFunktion} />
          <Button variant="contained" disabled={!person} onClick={() => ausfuehren(api(`${verein.pfad}/gruppen/${gruppe.id}/personen`, 'POST', { person_id: person, funktion }))}>Hinzufügen</Button>
        </Stack>
        {fehler && <Alert severity="error" sx={{ mt: 2 }}>{fehler}</Alert>}
      </DialogContent>
      <DialogActions><Button onClick={onZu}>Fertig</Button></DialogActions>
    </Dialog>
  );
}
