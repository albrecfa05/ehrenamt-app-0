import { Link } from 'react-router-dom';
import { Box, Button, Card, CardContent, Paper, Stack, Typography } from '@mui/material';
import { useDaten, type Aufgabe, type Termin } from '../api';
import { Geladen, Leer, Seite, useVerein } from '../bausteine';
import { TERMINARTEN, zeitpunkt } from '../texte';
import { AufgabenListe } from './Aufgaben';

type Daten = { aufgaben: Aufgabe[]; termine: Termin[]; zahlen: { offen: number; ueberfaellig: number; wartet: number; personen: number } };

export function Uebersicht() {
  const verein = useVerein();
  const daten = useDaten<Daten>(verein.pfad + '/uebersicht');
  return (
    <Seite titel="Übersicht" text={new Date().toLocaleDateString('de-DE', { weekday: 'long', day: 'numeric', month: 'long' })}>
      <Geladen von={daten}>
        {({ aufgaben, termine, zahlen }) => (
          <>
            <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr 1fr', sm: 'repeat(4, 1fr)' }, mb: 4 }}>
              <Zahl wert={zahlen.offen} name="offene Aufgaben" />
              <Zahl wert={zahlen.ueberfaellig} name="überfällig" warnung={zahlen.ueberfaellig > 0} />
              <Zahl wert={zahlen.wartet} name="warten auf etwas" />
              <Zahl wert={zahlen.personen} name="Personen" />
            </Box>
            <Box sx={{ display: 'grid', gap: 4, gridTemplateColumns: { xs: '1fr', lg: '3fr 2fr' }, alignItems: 'start' }}>
              <Box>
                <Kopf titel="Als Nächstes zu tun" ziel="/aufgaben" />
                {aufgaben.length ? <AufgabenListe aufgaben={aufgaben} onGeaendert={daten.neu} /> : <Leer>Nichts offen. 🎉</Leer>}
              </Box>
              <Box>
                <Kopf titel="Nächste Termine" ziel="/termine" />
                {termine.length ? (
                  <Stack spacing={1}>
                    {termine.map((t) => (
                      <Paper key={t.id} variant="outlined" sx={{ p: 2 }}>
                        <Typography sx={{ fontWeight: 700 }}>{t.titel}</Typography>
                        <Typography variant="body2" color="text.secondary">{zeitpunkt(t.beginn)} Uhr · {TERMINARTEN[t.art]}{t.ort && ' · ' + t.ort}</Typography>
                      </Paper>
                    ))}
                  </Stack>
                ) : <Leer>Keine kommenden Termine.</Leer>}
              </Box>
            </Box>
          </>
        )}
      </Geladen>
    </Seite>
  );
}

const Zahl = ({ wert, name, warnung }: { wert: number; name: string; warnung?: boolean }) => (
  <Card variant="outlined"><CardContent>
    <Typography sx={{ fontSize: 32, fontWeight: 800, lineHeight: 1.1 }} color={warnung ? 'error' : 'text.primary'}>{wert}</Typography>
    <Typography variant="body2" color="text.secondary">{name}</Typography>
  </CardContent></Card>
);

const Kopf = ({ titel, ziel }: { titel: string; ziel: string }) => (
  <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center', mb: 1 }}>
    <Typography variant="h6" component="h2">{titel}</Typography>
    <Button component={Link} to={ziel} size="small">Alle anzeigen</Button>
  </Stack>
);
