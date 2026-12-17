import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Chip from "@mui/material/Chip";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";

import { areaKindLabel } from "../../shared/format";
import { PageHeader } from "../../shared/PageHeader";
import { useMe } from "../auth/session";
import { StatusCard } from "../status/StatusCard";

export function HomePage() {
  const me = useMe();

  return (
    <>
      <PageHeader title={`Hallo ${me.user.displayName}`} description="Aufgaben, Abläufe und Ablage folgen in den nächsten Ausbaustufen." />
      <Stack spacing={3}>
        <Card variant="outlined">
          <CardContent>
            <Typography variant="h6" component="h2" gutterBottom>
              Deine Bereiche
            </Typography>
            {me.areas.length === 0 ? (
              <Typography color="text.secondary">
                {me.user.role === "admin"
                  ? "Noch keine Bereiche angelegt. Lege unter „Bereiche & Ämter“ deinen Verein oder Bezirk an."
                  : "Dir ist noch kein Bereich zugeordnet. Wende dich an einen Admin."}
              </Typography>
            ) : (
              <Stack direction="row" sx={{ flexWrap: "wrap", gap: 1 }}>
                {me.areas.map((a) => (
                  <Chip key={a.id} label={`${a.name} · ${areaKindLabel[a.kind]}`} />
                ))}
              </Stack>
            )}
          </CardContent>
        </Card>
        <StatusCard />
      </Stack>
    </>
  );
}
