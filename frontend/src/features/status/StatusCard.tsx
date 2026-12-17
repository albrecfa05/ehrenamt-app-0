import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Chip from "@mui/material/Chip";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";

import { useHealth } from "./useHealth";

export function StatusCard() {
  const { data, isPending, isError } = useHealth();

  const backend = isPending ? "pending" : isError ? "error" : "ok";
  const database = data?.database === "ok" ? "ok" : isPending ? "pending" : "error";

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

type State = "pending" | "ok" | "error";

const stateText: Record<State, string> = { pending: "prüfe …", ok: "erreichbar", error: "nicht erreichbar" };
const stateColor = { pending: "default", ok: "success", error: "error" } as const;

function StatusChip({ label, state }: { label: string; state: State }) {
  return <Chip label={`${label}: ${stateText[state]}`} color={stateColor[state]} variant="outlined" />;
}
