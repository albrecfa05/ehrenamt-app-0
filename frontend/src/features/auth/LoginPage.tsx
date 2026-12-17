import Button from "@mui/material/Button";
import TextField from "@mui/material/TextField";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { useState } from "react";

import { loginMutation } from "../../api/gen/@tanstack/react-query.gen";
import { ErrorAlert } from "../../shared/ErrorAlert";
import { AuthCard } from "./AuthCard";
import { meQueryKey } from "./session";

export function LoginPage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const search = useSearch({ from: "/anmelden" });
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  const login = useMutation({
    ...loginMutation(),
    onSuccess: async (me) => {
      queryClient.setQueryData(meQueryKey, me);
      await navigate({ to: search.redirect ?? "/" });
    },
  });

  return (
    <AuthCard title="Anmelden" onSubmit={() => login.mutate({ body: { username, password } })}>
      <ErrorAlert error={login.error} />
      <TextField label="Anmeldename" autoComplete="username" autoFocus required value={username} onChange={(e) => setUsername(e.target.value)} />
      <TextField label="Passwort" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
      <Button type="submit" variant="contained" size="large" loading={login.isPending} disabled={!username || !password}>
        Anmelden
      </Button>
    </AuthCard>
  );
}
