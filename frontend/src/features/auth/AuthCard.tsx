import VolunteerActivismIcon from "@mui/icons-material/VolunteerActivism";
import Box from "@mui/material/Box";
import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import type { FormEvent, ReactNode } from "react";

export function AuthCard({ title, intro, onSubmit, children }: { title: string; intro?: string; onSubmit: () => void; children: ReactNode }) {
  const submit = (e: FormEvent) => {
    e.preventDefault();
    onSubmit();
  };

  return (
    <Box sx={{ minHeight: "100vh", display: "grid", placeItems: "center", p: 2, bgcolor: "background.default" }}>
      <Card variant="outlined" sx={{ width: "100%", maxWidth: 420 }}>
        <CardContent sx={{ p: 4 }}>
          <Stack component="form" spacing={2.5} onSubmit={submit} noValidate>
            <Stack direction="row" spacing={1.5} sx={{ alignItems: "center", color: "primary.main" }}>
              <VolunteerActivismIcon />
              <Typography variant="h6" component="span">
                Ehrenamt
              </Typography>
            </Stack>
            <div>
              <Typography variant="h5" component="h1">
                {title}
              </Typography>
              {intro && <Typography color="text.secondary">{intro}</Typography>}
            </div>
            {children}
          </Stack>
        </CardContent>
      </Card>
    </Box>
  );
}
