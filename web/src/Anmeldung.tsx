import { useState, type FormEvent, type ReactNode } from 'react';
import { Alert, Box, Button, Paper, Stack, TextField, Typography } from '@mui/material';
import { api, fehlertext } from './api';
import { Feld } from './bausteine';

function Karte(p: { titel: string; text?: string; knopf: string; absenden: () => Promise<unknown>; children: ReactNode }) {
  const [fehler, setFehler] = useState('');
  const [laeuft, setLaeuft] = useState(false);
  const absenden = async (e: FormEvent) => {
    e.preventDefault();
    setLaeuft(true);
    setFehler('');
    try {
      await p.absenden();
    } catch (x) {
      setFehler(fehlertext(x));
      setLaeuft(false);
    }
  };
  return (
    <Box component="main" sx={{ minHeight: '100vh', display: 'grid', placeItems: 'center', p: 2 }}>
      <Paper variant="outlined" sx={{ p: { xs: 3, sm: 4 }, width: '100%', maxWidth: 460, borderTop: '6px solid', borderTopColor: 'secondary.main' }}>
        <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', mb: 3 }}>
          <Logo groesse={44} />
          <Box>
            <Typography sx={{ fontWeight: 800, fontSize: 22, lineHeight: 1.1 }}><Marke /></Typography>
            <Typography variant="body2" color="text.secondary">Die App fürs Ehrenamt</Typography>
          </Box>
        </Stack>
        <Typography variant="h5" component="h1" gutterBottom>{p.titel}</Typography>
        {p.text && <Typography color="text.secondary" sx={{ mb: 2 }}>{p.text}</Typography>}
        <form onSubmit={absenden}>
          <Stack spacing={2} sx={{ mt: 2 }}>
            {p.children}
            {fehler && <Alert severity="error">{fehler}</Alert>}
            <Button type="submit" size="large" variant="contained" disabled={laeuft}>{p.knopf}</Button>
          </Stack>
        </form>
      </Paper>
    </Box>
  );
}

export const Logo = ({ groesse }: { groesse: number }) => (
  <Box component="img" src="/logo.png" alt="" sx={{ width: groesse, height: groesse, borderRadius: 1, bgcolor: '#fff', p: '3px' }} />
);
export const Marke = () => <>Verein<Box component="span" sx={{ color: 'secondary.main' }}>X</Box>eins</>;

export function Anmelden({ onFertig }: { onFertig: () => void }) {
  const [name, setName] = useState('');
  const [passwort, setPasswort] = useState('');
  return (
    <Karte titel="Anmelden" knopf="Anmelden" absenden={async () => { await api('/anmelden', 'POST', { anmeldename: name, passwort }); onFertig(); }}>
      <Feld name="Anmeldename" wert={name} onWert={setName} pflicht fokus autoComplete="username" />
      <Feld name="Passwort" wert={passwort} onWert={setPasswort} pflicht art="password" autoComplete="current-password" />
    </Karte>
  );
}

export function Einrichten({ codeNoetig, onFertig }: { codeNoetig: boolean; onFertig: () => void }) {
  const [w, setW] = useState({ name: '', anmeldename: '', passwort: '', vereine: '', code: '' });
  const setze = (feld: keyof typeof w) => (wert: string) => setW((alt) => ({ ...alt, [feld]: wert }));
  return (
    <Karte titel="Ersteinrichtung" text="Lege deine Vereine und das erste Konto an. Es verwaltet alle hier genannten Vereine." knopf="App einrichten"
      absenden={async () => { await api('/einrichten', 'POST', { ...w, vereine: w.vereine.split('\n') }); onFertig(); }}>
      <TextField label="Vereine" value={w.vereine} onChange={(e) => setze('vereine')(e.target.value)} required multiline minRows={2} autoFocus helperText="Ein Verein pro Zeile" fullWidth />
      <Feld name="Dein Name" wert={w.name} onWert={setze('name')} pflicht autoComplete="name" />
      <Feld name="Anmeldename" wert={w.anmeldename} onWert={setze('anmeldename')} pflicht autoComplete="username" />
      <Feld name="Passwort" wert={w.passwort} onWert={setze('passwort')} pflicht art="password" autoComplete="new-password" />
      {codeNoetig && <Feld name="Einrichtungscode" wert={w.code} onWert={setze('code')} pflicht hilfe="Steht in den Einstellungen des Servers (EINRICHTUNGS_CODE)." />}
    </Karte>
  );
}
