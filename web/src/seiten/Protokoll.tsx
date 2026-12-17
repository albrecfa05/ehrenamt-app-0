import { Paper, Table, TableBody, TableCell, TableContainer, TableHead, TableRow } from '@mui/material';
import { useDaten } from '../api';
import { Geladen, Seite, useVerein } from '../bausteine';
import { zeitpunkt } from '../texte';

type Ereignis = { nr: number; zeitpunkt: string; wer: string | null; text: string; person: string | null };

export function Protokoll() {
  const verein = useVerein();
  const daten = useDaten<Ereignis[]>(verein.pfad + '/protokoll');
  return (
    <Seite titel="Protokoll" text="Die letzten 200 Änderungen. Einträge lassen sich nicht ändern oder löschen.">
      <Geladen von={daten}>
        {(liste) => (
          <TableContainer component={Paper} variant="outlined">
            <Table size="small">
              <TableHead><TableRow><TableCell>Wann</TableCell><TableCell>Wer</TableCell><TableCell>Was</TableCell></TableRow></TableHead>
              <TableBody>
                {liste.map((e) => (
                  <TableRow key={e.nr}>
                    <TableCell sx={{ whiteSpace: 'nowrap' }}>{zeitpunkt(e.zeitpunkt)}</TableCell>
                    <TableCell>{e.wer ?? '–'}</TableCell>
                    <TableCell>{e.text}{e.person && `: ${e.person}`}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Geladen>
    </Seite>
  );
}
