import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { Link, Navigate, Route, Routes, useLocation } from 'react-router-dom';
import {
  Alert, AppBar, Box, Button, CircularProgress, Divider, Drawer, IconButton, List, ListItemButton, ListItemIcon, ListItemText,
  Menu, MenuItem, TextField, Toolbar, Typography,
} from '@mui/material';
import AccountCircle from '@mui/icons-material/AccountCircle';
import CalendarMonth from '@mui/icons-material/CalendarMonth';
import Checklist from '@mui/icons-material/Checklist';
import Dashboard from '@mui/icons-material/Dashboard';
import Groups from '@mui/icons-material/Groups';
import History from '@mui/icons-material/History';
import ManageAccounts from '@mui/icons-material/ManageAccounts';
import MenuIcon from '@mui/icons-material/Menu';
import Person from '@mui/icons-material/Person';
import { ABGEMELDET, ApiFehler, api, fehlertext, type Ich } from './api';
import { Anmelden, Einrichten, Logo, Marke } from './Anmeldung';
import { Feld, Formular, VereinKontext } from './bausteine';
import { Aufgaben } from './seiten/Aufgaben';
import { Gruppen } from './seiten/Gruppen';
import { Konten } from './seiten/Konten';
import { Personen } from './seiten/Personen';
import { Protokoll } from './seiten/Protokoll';
import { Termine } from './seiten/Termine';
import { Uebersicht } from './seiten/Uebersicht';

type Stand = { art: 'laedt' } | { art: 'anmelden' } | { art: 'einrichten'; code: boolean } | { art: 'fehler'; text: string } | { art: 'da'; ich: Ich };

export function App() {
  const [stand, setStand] = useState<Stand>({ art: 'laedt' });
  const laden = useCallback(async () => {
    try {
      setStand({ art: 'da', ich: await api<Ich>('/ich') });
    } catch (e) {
      if (!(e instanceof ApiFehler) || e.status !== 401) return setStand({ art: 'fehler', text: fehlertext(e) });
      try {
        const s = await api<{ eingerichtet: boolean; code_noetig: boolean }>('/status');
        setStand(s.eingerichtet ? { art: 'anmelden' } : { art: 'einrichten', code: s.code_noetig });
      } catch (x) {
        setStand({ art: 'fehler', text: fehlertext(x) });
      }
    }
  }, []);
  useEffect(() => {
    laden();
    window.addEventListener(ABGEMELDET, laden);
    return () => window.removeEventListener(ABGEMELDET, laden);
  }, [laden]);

  switch (stand.art) {
    case 'laedt': return <Box sx={{ p: 8, textAlign: 'center' }}><CircularProgress aria-label="Lädt" /></Box>;
    case 'fehler': return <Box sx={{ p: 4 }}><Alert severity="error" action={<Button color="inherit" onClick={laden}>Erneut versuchen</Button>}>{stand.text}</Alert></Box>;
    case 'anmelden': return <Anmelden onFertig={laden} />;
    case 'einrichten': return <Einrichten codeNoetig={stand.code} onFertig={laden} />;
    case 'da': return <Rahmen ich={stand.ich} onAbgemeldet={laden} />;
  }
}

const BREITE = 240;
const MENUE: { pfad: string; name: string; symbol: ReactNode; seite: ReactNode; verwaltung?: boolean }[] = [
  { pfad: '/', name: 'Übersicht', symbol: <Dashboard />, seite: <Uebersicht /> },
  { pfad: '/aufgaben', name: 'Aufgaben', symbol: <Checklist />, seite: <Aufgaben /> },
  { pfad: '/termine', name: 'Termine', symbol: <CalendarMonth />, seite: <Termine /> },
  { pfad: '/personen', name: 'Personen', symbol: <Person />, seite: <Personen /> },
  { pfad: '/gruppen', name: 'Gruppen', symbol: <Groups />, seite: <Gruppen /> },
  { pfad: '/protokoll', name: 'Protokoll', symbol: <History />, seite: <Protokoll />, verwaltung: true },
  { pfad: '/konten', name: 'Zugänge', symbol: <ManageAccounts />, seite: <Konten />, verwaltung: true },
];

function Rahmen({ ich, onAbgemeldet }: { ich: Ich; onAbgemeldet: () => void }) {
  const ort = useLocation();
  const [vereinId, setVereinId] = useState(() => localStorage.getItem('vx_verein'));
  const [menueOffen, setMenueOffen] = useState(false);
  const [konto, setKonto] = useState<HTMLElement | null>(null);
  const [passwort, setPasswort] = useState(false);
  const verein = ich.vereine.find((v) => v.id === vereinId) ?? ich.vereine[0];
  const menue = MENUE.filter((m) => verein && (!m.verwaltung || verein.rolle === 'verwaltung'));

  const waehlen = (id: string) => { localStorage.setItem('vx_verein', id); setVereinId(id); };
  const abmelden = async () => { try { await api('/abmelden', 'POST'); } finally { onAbgemeldet(); } };

  const navigation = (
    <Box component="nav" aria-label="Hauptmenü">
      <Toolbar />
      {ich.vereine.length > 1 && (
        <Box sx={{ p: 2, pt: 3, pb: 1 }}>
          <TextField select size="small" label="Verein" value={verein.id} onChange={(e) => waehlen(e.target.value)} fullWidth>
            {ich.vereine.map((v) => <MenuItem key={v.id} value={v.id}>{v.name}</MenuItem>)}
          </TextField>
        </Box>
      )}
      <List>
        {menue.map((m) => (
          <ListItemButton key={m.pfad} component={Link} to={m.pfad} selected={ort.pathname === m.pfad} onClick={() => setMenueOffen(false)}>
            <ListItemIcon sx={{ minWidth: 40 }}>{m.symbol}</ListItemIcon>
            <ListItemText primary={m.name} />
          </ListItemButton>
        ))}
      </List>
    </Box>
  );

  return (
    <Box sx={{ display: 'flex' }}>
      <AppBar position="fixed" color="inherit" elevation={0} sx={{ zIndex: (t) => t.zIndex.drawer + 1, borderTop: '5px solid', borderTopColor: 'secondary.main', borderBottom: '1px solid', borderBottomColor: 'divider' }}>
        <Toolbar>
          <IconButton edge="start" aria-label="Menü" onClick={() => setMenueOffen(true)} sx={{ mr: 1, display: { md: 'none' } }}><MenuIcon /></IconButton>
          <Logo groesse={36} />
          <Typography sx={{ ml: 1.5, fontWeight: 800, fontSize: 20 }}><Marke /></Typography>
          {verein && <Typography color="text.secondary" noWrap sx={{ ml: 2, display: { xs: 'none', sm: 'block' } }}>{verein.name}</Typography>}
          <Box sx={{ flexGrow: 1 }} />
          <Button color="inherit" startIcon={<AccountCircle />} onClick={(e) => setKonto(e.currentTarget)}>{ich.konto.name.split(' ')[0]}</Button>
          <Menu anchorEl={konto} open={!!konto} onClose={() => setKonto(null)}>
            <MenuItem disabled>{ich.konto.name} ({ich.konto.anmeldename})</MenuItem>
            <Divider />
            <MenuItem onClick={() => { setKonto(null); setPasswort(true); }}>Passwort ändern</MenuItem>
            <MenuItem onClick={abmelden}>Abmelden</MenuItem>
          </Menu>
        </Toolbar>
      </AppBar>
      <Drawer variant="temporary" open={menueOffen} onClose={() => setMenueOffen(false)} sx={{ display: { md: 'none' }, '& .MuiDrawer-paper': { width: BREITE } }}>{navigation}</Drawer>
      <Drawer variant="permanent" sx={{ display: { xs: 'none', md: 'block' }, width: BREITE, flexShrink: 0, '& .MuiDrawer-paper': { width: BREITE } }}>{navigation}</Drawer>
      <Box component="main" sx={{ flexGrow: 1, minWidth: 0, p: { xs: 2, sm: 4 }, maxWidth: 1200 }}>
        <Toolbar />
        {verein ? (
          // Beim Vereinswechsel alles neu aufbauen, damit nie Daten des anderen Vereins stehen bleiben
          <VereinKontext.Provider value={verein} key={verein.id}>
            <Routes>
              {menue.map((m) => <Route key={m.pfad} path={m.pfad} element={m.seite} />)}
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </VereinKontext.Provider>
        ) : <Alert severity="info">Dein Konto gehört noch zu keinem Verein. Bitte wende dich an die Verwaltung deines Vereins.</Alert>}
      </Box>
      {passwort && <PasswortDialog onZu={() => setPasswort(false)} />}
    </Box>
  );
}

function PasswortDialog({ onZu }: { onZu: () => void }) {
  const [bisher, setBisher] = useState('');
  const [neu, setNeu] = useState('');
  return (
    <Formular titel="Passwort ändern" onZu={onZu} onFertig={() => undefined} speichern={() => api('/passwort', 'POST', { bisher, neu })}>
      <Feld name="Bisheriges Passwort" wert={bisher} onWert={setBisher} art="password" pflicht fokus autoComplete="current-password" />
      <Feld name="Neues Passwort" wert={neu} onWert={setNeu} art="password" pflicht autoComplete="new-password" hilfe="Alle anderen Geräte werden dabei abgemeldet." />
    </Formular>
  );
}
