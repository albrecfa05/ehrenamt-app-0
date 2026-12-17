import TextField from "@mui/material/TextField";

import { MIN_PASSWORD_LENGTH } from "./password";

type Props = {
  password: string;
  repeat: string;
  onPassword: (v: string) => void;
  onRepeat: (v: string) => void;
  label?: string;
};

export function PasswordFields({ password, repeat, onPassword, onRepeat, label = "Passwort" }: Props) {
  const tooShort = password !== "" && password.length < MIN_PASSWORD_LENGTH;
  const mismatch = repeat !== "" && password !== repeat;

  return (
    <>
      <TextField
        label={label}
        type="password"
        autoComplete="new-password"
        required
        value={password}
        onChange={(e) => onPassword(e.target.value)}
        error={tooShort}
        helperText={`Mindestens ${MIN_PASSWORD_LENGTH} Zeichen`}
      />
      <TextField
        label={`${label} wiederholen`}
        type="password"
        autoComplete="new-password"
        required
        value={repeat}
        onChange={(e) => onRepeat(e.target.value)}
        error={mismatch}
        helperText={mismatch ? "Die Passwörter stimmen nicht überein" : " "}
      />
    </>
  );
}
