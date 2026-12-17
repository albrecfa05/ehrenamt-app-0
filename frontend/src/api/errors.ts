import type { Error as ApiErrorBody } from "./gen";

export function isApiError(err: unknown): err is ApiErrorBody {
  return typeof err === "object" && err !== null && "code" in err && "message" in err;
}

export function hasErrorCode(err: unknown, code: string): boolean {
  return isApiError(err) && err.code === code;
}

export function errorMessage(err: unknown): string {
  if (isApiError(err)) {
    return err.message;
  }
  return "Der Server ist gerade nicht erreichbar. Bitte versuche es gleich noch einmal.";
}
