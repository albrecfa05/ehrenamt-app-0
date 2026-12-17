import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import FormControlLabel from "@mui/material/FormControlLabel";
import MenuItem from "@mui/material/MenuItem";
import Stack from "@mui/material/Stack";
import Switch from "@mui/material/Switch";
import TextField from "@mui/material/TextField";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";

import type { Area, AreaKind } from "../../api/gen";
import { createAreaMutation, listAreasQueryKey, updateAreaMutation } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { areaKindLabel } from "../../shared/format";
import { meQueryKey } from "../auth/session";

export function AreaDialog({ area, onClose }: { area?: Area; onClose: () => void }) {
  const queryClient = useQueryClient();
  const [name, setName] = useState(area?.name ?? "");
  const [kind, setKind] = useState<AreaKind>(area?.kind ?? "club");
  const [active, setActive] = useState(area?.active ?? true);

  const onSuccess = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: listAreasQueryKey() }),
      queryClient.invalidateQueries({ queryKey: meQueryKey }),
    ]);
    onClose();
  };
  const create = useMutation({ ...createAreaMutation(), onSuccess });
  const update = useMutation({ ...updateAreaMutation(), onSuccess });
  const mutation = area ? update : create;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (area) {
      update.mutate({ path: { areaId: area.id }, body: { name, kind, active } });
    } else {
      create.mutate({ body: { name, kind } });
    }
  };

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="xs">
      <form onSubmit={submit} noValidate>
        <DialogTitle>{area ? "Bereich bearbeiten" : "Bereich anlegen"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2.5} sx={{ pt: 1 }}>
            <ErrorAlert error={mutation.error} />
            <TextField label="Name" autoFocus required value={name} onChange={(e) => setName(e.target.value)} />
            <TextField select label="Art" value={kind} onChange={(e) => setKind(e.target.value as AreaKind)}>
              {Object.entries(areaKindLabel).map(([value, label]) => (
                <MenuItem key={value} value={value}>
                  {label}
                </MenuItem>
              ))}
            </TextField>
            {area && <FormControlLabel control={<Switch checked={active} onChange={(e) => setActive(e.target.checked)} />} label="Aktiv" />}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose}>Abbrechen</Button>
          <Button type="submit" variant="contained" loading={mutation.isPending} disabled={!name.trim()}>
            Speichern
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
