import Alert from "@mui/material/Alert";

import { errorMessage } from "../api/errors";

export function ErrorAlert({ error }: { error: unknown }) {
  if (!error) {
    return null;
  }
  return <Alert severity="error">{errorMessage(error)}</Alert>;
}
