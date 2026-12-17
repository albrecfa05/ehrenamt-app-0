import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Chip from "@mui/material/Chip";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";

import { useHealth } from "./useHealth";

type State = "pending" | "ok" | "error";

export function StatusCard() {
  const { data, isPending, isError } = useHealth();

  let backend: State = "ok";
  let database: State = data?.database === "ok" ? "ok" : "error";
  if (isPending) {
    backend = database = "pending";
  } else if (isError) {
    backend = database = "error";
  }

  return (
    <Card variant="outlined">
      <CardContent>
        <Typography variant="h6" component="h3" gutterBottom>
          Systemstatus
        </Typography>
        <Stack direction="row" spacing={1}>
          <StatusChip label="Backend" state={backend} />
          <StatusChip label="Datenbank" state={database} />
        </Stack>
      </CardContent>
    </Card>
  );
}

const stateText: Record<State, string> = { pending: "prüfe …", ok: "erreichbar", error: "nicht erreichbar" };
const stateColor = { pending: "default", ok: "success", error: "error" } as const;

function StatusChip({ label, state }: { label: string; state: State }) {
  return <Chip label={`${label}: ${stateText[state]}`} color={stateColor[state]} variant="outlined" />;
}
