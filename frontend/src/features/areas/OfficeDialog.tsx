import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import MenuItem from "@mui/material/MenuItem";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";

import type { Office } from "../../api/gen";
import {
  createOfficeMutation,
  listOfficesQueryKey,
  listUsersOptions,
  updateOfficeMutation,
} from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";

const NONE = "";

export function OfficeDialog({ areaId, office, onClose }: { areaId: number; office?: Office; onClose: () => void }) {
  const queryClient = useQueryClient();
  const users = useQuery(listUsersOptions());
  const [name, setName] = useState(office?.name ?? "");
  const [holderId, setHolderId] = useState(office?.holder?.id.toString() ?? NONE);
  const [deputyId, setDeputyId] = useState(office?.deputy?.id.toString() ?? NONE);

  const onSuccess = async () => {
    await queryClient.invalidateQueries({ queryKey: listOfficesQueryKey({ path: { areaId } }) });
    onClose();
  };
  const create = useMutation({ ...createOfficeMutation(), onSuccess });
  const update = useMutation({ ...updateOfficeMutation(), onSuccess });
  const mutation = office ? update : create;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const body = {
      name,
      holderId: holderId === NONE ? undefined : Number(holderId),
      deputyId: deputyId === NONE ? undefined : Number(deputyId),
    };
    if (office) {
      update.mutate({ path: { officeId: office.id }, body });
    } else {
      create.mutate({ path: { areaId }, body });
    }
  };

  const activeUsers = users.data?.filter((u) => u.active) ?? [];
  const personSelect = (label: string, value: string, onChange: (v: string) => void) => (
    <TextField select label={label} value={value} onChange={(e) => onChange(e.target.value)}>
      <MenuItem value={NONE}>
        <em>niemand</em>
      </MenuItem>
      {activeUsers.map((u) => (
        <MenuItem key={u.id} value={u.id.toString()}>
          {u.displayName}
        </MenuItem>
      ))}
    </TextField>
  );

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="xs">
      <form onSubmit={submit} noValidate>
        <DialogTitle>{office ? "Amt bearbeiten" : "Amt hinzufügen"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2.5} sx={{ pt: 1 }}>
            <ErrorAlert error={mutation.error ?? users.error} />
            <TextField label="Bezeichnung" placeholder="z. B. Kassenwart" autoFocus required value={name} onChange={(e) => setName(e.target.value)} />
            {personSelect("Inhaber", holderId, setHolderId)}
            {personSelect("Vertretung", deputyId, setDeputyId)}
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
