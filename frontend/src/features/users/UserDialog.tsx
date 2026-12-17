import Autocomplete from "@mui/material/Autocomplete";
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

import type { Area, Role, User, UserWithTemporaryPassword } from "../../api/gen";
import { createUserMutation, listUsersQueryKey, updateUserMutation } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { roleLabel } from "../../shared/format";
import { meQueryKey } from "../auth/session";

type Props = {
  user?: User;
  areas: Area[];
  onClose: () => void;
  onCreated: (result: UserWithTemporaryPassword) => void;
};

export function UserDialog({ user, areas, onClose, onCreated }: Props) {
  const queryClient = useQueryClient();
  const [username, setUsername] = useState(user?.username ?? "");
  const [displayName, setDisplayName] = useState(user?.displayName ?? "");
  const [role, setRole] = useState<Role>(user?.role ?? "contributor");
  const [active, setActive] = useState(user?.active ?? true);
  const [areaIds, setAreaIds] = useState<number[]>(user?.areaIds ?? []);

  const refresh = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: listUsersQueryKey() }),
      queryClient.invalidateQueries({ queryKey: meQueryKey }),
    ]);
  const create = useMutation({
    ...createUserMutation(),
    onSuccess: async (result) => {
      await refresh();
      onClose();
      onCreated(result);
    },
  });
  const update = useMutation({
    ...updateUserMutation(),
    onSuccess: async () => {
      await refresh();
      onClose();
    },
  });
  const mutation = user ? update : create;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (user) {
      update.mutate({ path: { userId: user.id }, body: { displayName, role, active, areaIds } });
    } else {
      create.mutate({ body: { username, displayName, role, areaIds } });
    }
  };

  const valid = displayName.trim() !== "" && (user !== undefined || /^[A-Za-z0-9._-]{3,64}$/.test(username));

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="sm">
      <form onSubmit={submit} noValidate>
        <DialogTitle>{user ? `${user.displayName} bearbeiten` : "Konto anlegen"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2.5} sx={{ pt: 1 }}>
            <ErrorAlert error={mutation.error} />
            <TextField label="Name" autoFocus required value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
            <TextField
              label="Anmeldename"
              required
              value={username}
              disabled={user !== undefined}
              onChange={(e) => setUsername(e.target.value)}
              helperText={user ? "Der Anmeldename lässt sich nicht ändern." : "3–64 Zeichen: Buchstaben, Ziffern, Punkt, Binde- oder Unterstrich"}
            />
            <TextField select label="Rolle" value={role} onChange={(e) => setRole(e.target.value as Role)}>
              {Object.entries(roleLabel).map(([value, label]) => (
                <MenuItem key={value} value={value}>
                  {label}
                </MenuItem>
              ))}
            </TextField>
            <Autocomplete
              multiple
              options={areas}
              getOptionLabel={(a) => a.name}
              value={areas.filter((a) => areaIds.includes(a.id))}
              onChange={(_, selected) => setAreaIds(selected.map((a) => a.id))}
              disabled={role === "admin"}
              renderInput={(params) => (
                <TextField {...params} label="Bereiche" helperText={role === "admin" ? "Admins sehen alle Bereiche." : "Nur diese Bereiche sind sichtbar."} />
              )}
            />
            {user && <FormControlLabel control={<Switch checked={active} onChange={(e) => setActive(e.target.checked)} />} label="Konto aktiv" />}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose}>Abbrechen</Button>
          <Button type="submit" variant="contained" loading={mutation.isPending} disabled={!valid}>
            Speichern
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
