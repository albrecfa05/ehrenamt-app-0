import Alert from "@mui/material/Alert";
import Button from "@mui/material/Button";
import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState, type FormEvent } from "react";

import { changePasswordMutation } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { PageHeader } from "../../shared/PageHeader";
import { passwordsValid } from "./password";
import { PasswordFields } from "./PasswordFields";
import { meQueryKey, useMe } from "./session";

export function ChangePasswordPage() {
  const me = useMe();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [repeat, setRepeat] = useState("");
  const [done, setDone] = useState(false);
  const forced = me.user.mustChangePassword;

  const change = useMutation({
    ...changePasswordMutation(),
    onSuccess: async () => {
      setCurrent("");
      setNext("");
      setRepeat("");
      await queryClient.invalidateQueries({ queryKey: meQueryKey });
      if (forced) {
        await navigate({ to: "/" });
      } else {
        setDone(true);
      }
    },
  });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    setDone(false);
    change.mutate({ body: { currentPassword: current, newPassword: next } });
  };

  return (
    <>
      <PageHeader title="Passwort ändern" description="Andere Anmeldungen mit diesem Konto werden dabei beendet." />
      <Card variant="outlined" sx={{ maxWidth: 480 }}>
        <CardContent>
          <Stack component="form" spacing={2.5} onSubmit={submit} noValidate>
            {forced && <Alert severity="info">Du hast ein vorläufiges Passwort bekommen. Bitte lege jetzt ein eigenes fest.</Alert>}
            {done && <Alert severity="success">Dein Passwort wurde geändert.</Alert>}
            <ErrorAlert error={change.error} />
            <TextField
              label={forced ? "Vorläufiges Passwort" : "Bisheriges Passwort"}
              type="password"
              autoComplete="current-password"
              required
              value={current}
              onChange={(e) => setCurrent(e.target.value)}
            />
            <PasswordFields password={next} repeat={repeat} onPassword={setNext} onRepeat={setRepeat} label="Neues Passwort" />
            <Button type="submit" variant="contained" loading={change.isPending} disabled={!current || !passwordsValid(next, repeat)}>
              Passwort ändern
            </Button>
          </Stack>
        </CardContent>
      </Card>
    </>
  );
}
