import { createContext, useContext, useEffect, useState, type FormEvent, type ReactNode } from 'react';
import { Alert, Box, Button, Chip, CircularProgress, Dialog, DialogActions, DialogContent, DialogTitle, MenuItem, Stack, TextField, Typography } from '@mui/material';
import { api, fehlertext, type Status, type Verein } from './api';
import { STATUS } from './texte';

// ---------- Aktueller Verein ----------

export const VereinKontext = createContext<Verein | null>(null);

export function useVerein() {
  const v = useContext(VereinKontext);
  if (!v) throw new Error('Kein Verein gewählt');
  return { ...v, pfad: '/vereine/' + v.id, verwaltung: v.rolle === 'verwaltung' };
}

// ---------- Seite ----------

export function Seite(p: { titel: string; text?: string; aktion?: ReactNode; children: ReactNode }) {
  return (
    <Box>
      <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 2, mb: 3 }}>
        <Box>
          <Typography variant="h4" component="h1">{p.titel}</Typography>
          {p.text && <Typography color="text.secondary">{p.text}</Typography>}
        </Box>
        {p.aktion}
      </Stack>
      {p.children}
    </Box>
  );
}

/** Zeigt Ladezustand und Fehler einheitlich an, sonst den Inhalt. */
export function Geladen<T>(p: { von: { daten?: T; fehler?: string; neu: () => void }; children: (daten: T) => ReactNode }) {
  if (p.von.fehler) return <Alert severity="error" action={<Button color="inherit" onClick={p.von.neu}>Erneut versuchen</Button>}>{p.von.fehler}</Alert>;
  if (!p.von.daten) return <Box sx={{ py: 6, textAlign: 'center' }}><CircularProgress aria-label="Lädt" /></Box>;
  return <>{p.children(p.von.daten)}</>;
}

export const Leer = ({ children }: { children: ReactNode }) => (
  <Box sx={{ p: 3, border: '1px dashed', borderColor: 'divider', borderRadius: 1, color: 'text.secondary' }}>{children}</Box>
);

const STATUSFARBE = { offen: 'default', in_arbeit: 'primary', wartet: 'secondary', erledigt: 'success' } as const;
export const StatusChip = ({ status }: { status: Status }) => <Chip size="small" color={STATUSFARBE[status]} label={STATUS[status]} />;

// ---------- Formular im Dialog ----------

type FormularProps = {
  titel: string;
  onZu: () => void;
  /** Speichert; ein Fehler bleibt im Dialog sichtbar. */
  speichern: () => Promise<unknown>;
  /** Löschen fragt immer noch einmal nach. */
  loeschen?: { frage: string; aktion: () => Promise<unknown> };
  knopf?: string;
  onFertig: () => void;
  children: ReactNode;
};

export function Formular(p: FormularProps) {
  const [fehler, setFehler] = useState('');
  const [laeuft, setLaeuft] = useState(false);
  const [sicher, setSicher] = useState(false);

  const ausfuehren = async (aktion: () => Promise<unknown>) => {
    setLaeuft(true);
    setFehler('');
    try {
      await aktion();
      p.onFertig();
      p.onZu();
    } catch (e) {
      setFehler(fehlertext(e));
      setLaeuft(false);
    }
  };
  const absenden = (e: FormEvent) => {
    e.preventDefault();
    ausfuehren(p.speichern);
  };

  return (
    <Dialog open onClose={laeuft ? undefined : p.onZu} fullWidth maxWidth="sm">
      <form onSubmit={absenden}>
        <DialogTitle>{p.titel}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            {p.children}
            {sicher && <Alert severity="warning">{p.loeschen?.frage}</Alert>}
            {fehler && <Alert severity="error">{fehler}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          {p.loeschen && (
            <Button color="error" disabled={laeuft} sx={{ mr: 'auto' }} variant={sicher ? 'contained' : 'text'}
              onClick={() => (sicher ? ausfuehren(p.loeschen!.aktion) : setSicher(true))}>
              {sicher ? 'Ja, löschen' : 'Löschen'}
            </Button>
          )}
          <Button onClick={p.onZu} disabled={laeuft}>Abbrechen</Button>
          <Button type="submit" variant="contained" disabled={laeuft}>{p.knopf ?? 'Speichern'}</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}

export function Feld(p: {
  name: string; wert: string; onWert: (w: string) => void; pflicht?: boolean; art?: string;
  mehrzeilig?: boolean; hilfe?: string; fokus?: boolean; autoComplete?: string;
}) {
  const zeit = p.art === 'date' || p.art === 'datetime-local';
  return (
    <TextField label={p.name} value={p.wert} onChange={(e) => p.onWert(e.target.value)} required={p.pflicht} type={p.art ?? 'text'}
      multiline={p.mehrzeilig} minRows={p.mehrzeilig ? 3 : undefined} helperText={p.hilfe} autoFocus={p.fokus} autoComplete={p.autoComplete ?? 'off'}
      slotProps={zeit ? { inputLabel: { shrink: true } } : undefined} fullWidth />
  );
}

export function Auswahl(p: { name: string; wert: string; onWert: (w: string) => void; optionen: Record<string, string>; leer?: string }) {
  return (
    <TextField select label={p.name} value={p.wert} onChange={(e) => p.onWert(e.target.value)} fullWidth>
      {p.leer !== undefined && <MenuItem value=""><em>{p.leer}</em></MenuItem>}
      {Object.entries(p.optionen).map(([wert, text]) => <MenuItem key={wert} value={wert}>{text}</MenuItem>)}
    </TextField>
  );
}

/** Auswahlliste aus Datensätzen des Vereins, z. B. Personen oder Termine. */
export function useOptionen<T extends { id: string }>(pfad: string, text: (t: T) => string) {
  const verein = useVerein();
  const [liste, setListe] = useState<T[]>([]);
  useEffect(() => {
    let aktuell = true;
    api<T[]>(verein.pfad + pfad).then((l) => aktuell && setListe(l), () => undefined);
    return () => { aktuell = false; };
  }, [verein.pfad, pfad]);
  return Object.fromEntries(liste.map((t) => [t.id, text(t)]));
}
