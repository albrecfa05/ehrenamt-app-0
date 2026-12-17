import VolunteerActivismIcon from "@mui/icons-material/VolunteerActivism";
import AppBar from "@mui/material/AppBar";
import Container from "@mui/material/Container";
import Stack from "@mui/material/Stack";
import Toolbar from "@mui/material/Toolbar";
import Typography from "@mui/material/Typography";

import { StatusCard } from "../features/status/StatusCard";

export function App() {
  return (
    <>
      <AppBar position="static">
        <Toolbar>
          <VolunteerActivismIcon sx={{ mr: 1.5 }} />
          <Typography variant="h6" component="h1">
            Ehrenamt
          </Typography>
        </Toolbar>
      </AppBar>
      <Container maxWidth="md" sx={{ py: 4 }}>
        <Stack spacing={3}>
          <Typography variant="h4" component="h2">
            Willkommen
          </Typography>
          <Typography color="text.secondary">
            Grundgerüst der Ehrenamts-App. Fachliche Funktionen folgen.
          </Typography>
          <StatusCard />
        </Stack>
      </Container>
    </>
  );
}
