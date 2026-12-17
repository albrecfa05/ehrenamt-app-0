import AddIcon from "@mui/icons-material/Add";
import EditIcon from "@mui/icons-material/Edit";
import Button from "@mui/material/Button";
import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Chip from "@mui/material/Chip";
import CircularProgress from "@mui/material/CircularProgress";
import IconButton from "@mui/material/IconButton";
import Stack from "@mui/material/Stack";
import Tooltip from "@mui/material/Tooltip";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { Area } from "../../api/gen";
import { listAreasOptions } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { areaKindLabel } from "../../shared/format";
import { PageHeader } from "../../shared/PageHeader";
import { useMe } from "../auth/session";
import { AreaDialog } from "./AreaDialog";
import { OfficesTable } from "./OfficesTable";

export function AreasPage() {
  const me = useMe();
  const isAdmin = me.user.role === "admin";
  const areas = useQuery(listAreasOptions());
  const [editing, setEditing] = useState<Area | "new" | null>(null);

  return (
    <>
      <PageHeader
        title="Bereiche & Ämter"
        description="Vereine und Bezirk mit ihren Ämtern, Inhabern und Vertretungen."
        action={
          isAdmin && (
            <Button variant="contained" startIcon={<AddIcon />} onClick={() => setEditing("new")}>
              Bereich anlegen
            </Button>
          )
        }
      />
      <ErrorAlert error={areas.error} />
      {areas.isPending && <CircularProgress />}
      {areas.data?.length === 0 && <Typography color="text.secondary">Noch keine Bereiche vorhanden.</Typography>}

      <Stack spacing={3}>
        {areas.data?.map((area) => (
          <Card key={area.id} variant="outlined" sx={{ opacity: area.active ? 1 : 0.6 }}>
            <CardContent>
              <Stack direction="row" spacing={1} sx={{ alignItems: "center", mb: 2 }}>
                <Typography variant="h6" component="h2">
                  {area.name}
                </Typography>
                <Chip size="small" label={areaKindLabel[area.kind]} />
                {!area.active && <Chip size="small" color="warning" label="inaktiv" />}
                {isAdmin && (
                  <Tooltip title="Bereich bearbeiten">
                    <IconButton size="small" onClick={() => setEditing(area)} aria-label={`${area.name} bearbeiten`}>
                      <EditIcon fontSize="small" />
                    </IconButton>
                  </Tooltip>
                )}
              </Stack>
              <OfficesTable area={area} editable={isAdmin} />
            </CardContent>
          </Card>
        ))}
      </Stack>

      {editing && <AreaDialog area={editing === "new" ? undefined : editing} onClose={() => setEditing(null)} />}
    </>
  );
}
