import AddIcon from "@mui/icons-material/Add";
import Button from "@mui/material/Button";
import Card from "@mui/material/Card";
import Chip from "@mui/material/Chip";
import CircularProgress from "@mui/material/CircularProgress";
import Stack from "@mui/material/Stack";
import Table from "@mui/material/Table";
import TableBody from "@mui/material/TableBody";
import TableCell from "@mui/material/TableCell";
import TableContainer from "@mui/material/TableContainer";
import TableHead from "@mui/material/TableHead";
import TableRow from "@mui/material/TableRow";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import type { User, UserWithTemporaryPassword } from "../../api/gen";
import { listAreasOptions, listUsersOptions, listUsersQueryKey, resetUserPasswordMutation } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { formatDateTime, roleLabel } from "../../shared/format";
import { PageHeader } from "../../shared/PageHeader";
import { TemporaryPasswordDialog } from "./TemporaryPasswordDialog";
import { UserDialog } from "./UserDialog";

export function UsersPage() {
  const queryClient = useQueryClient();
  const users = useQuery(listUsersOptions());
  const areas = useQuery(listAreasOptions());
  const [editing, setEditing] = useState<User | "new" | null>(null);
  const [issued, setIssued] = useState<UserWithTemporaryPassword | null>(null);

  const reset = useMutation({
    ...resetUserPasswordMutation(),
    onSuccess: async (result) => {
      setIssued(result);
      await queryClient.invalidateQueries({ queryKey: listUsersQueryKey() });
    },
  });

  const areaName = (id: number) => areas.data?.find((a) => a.id === id)?.name ?? `#${id}`;
  const confirmReset = (user: User) => {
    if (window.confirm(`Passwort von ${user.displayName} zurücksetzen? Alle Anmeldungen dieses Kontos werden beendet.`)) {
      reset.mutate({ path: { userId: user.id } });
    }
  };

  return (
    <>
      <PageHeader
        title="Konten"
        description="Wer die App nutzen darf. Admins sehen alle Bereiche, Zuarbeitende nur die zugeordneten."
        action={
          <Button variant="contained" startIcon={<AddIcon />} onClick={() => setEditing("new")}>
            Konto anlegen
          </Button>
        }
      />
      <Stack spacing={2}>
        <ErrorAlert error={users.error ?? reset.error} />
        {users.isPending && <CircularProgress />}
        {users.data && (
          <Card variant="outlined">
            <TableContainer>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableCell>Name</TableCell>
                    <TableCell>Anmeldename</TableCell>
                    <TableCell>Rolle</TableCell>
                    <TableCell>Bereiche</TableCell>
                    <TableCell>Letzte Anmeldung</TableCell>
                    <TableCell align="right" />
                  </TableRow>
                </TableHead>
                <TableBody>
                  {users.data.map((user) => (
                    <TableRow key={user.id} sx={{ opacity: user.active ? 1 : 0.6 }}>
                      <TableCell>
                        <Stack direction="row" spacing={1} sx={{ alignItems: "center" }}>
                          <span>{user.displayName}</span>
                          {!user.active && <Chip size="small" label="deaktiviert" />}
                          {user.active && user.mustChangePassword && <Chip size="small" color="info" variant="outlined" label="vorläufiges Passwort" />}
                        </Stack>
                      </TableCell>
                      <TableCell>{user.username}</TableCell>
                      <TableCell>{roleLabel[user.role]}</TableCell>
                      <TableCell>
                        {user.role === "admin" ? "alle" : user.areaIds.map(areaName).join(", ") || "–"}
                      </TableCell>
                      <TableCell>{formatDateTime(user.lastLoginAt)}</TableCell>
                      <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
                        <Button size="small" onClick={() => setEditing(user)}>
                          Bearbeiten
                        </Button>
                        <Button size="small" onClick={() => confirmReset(user)} disabled={!user.active}>
                          Passwort zurücksetzen
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          </Card>
        )}
      </Stack>

      {editing && (
        <UserDialog
          user={editing === "new" ? undefined : editing}
          areas={areas.data ?? []}
          onClose={() => setEditing(null)}
          onCreated={setIssued}
        />
      )}
      {issued && <TemporaryPasswordDialog result={issued} onClose={() => setIssued(null)} />}
    </>
  );
}
