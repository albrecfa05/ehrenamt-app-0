import type { AreaKind, Role } from "../api/gen";

export const roleLabel: Record<Role, string> = {
  admin: "Admin",
  contributor: "Zuarbeit",
};

export const areaKindLabel: Record<AreaKind, string> = {
  club: "Verein",
  district: "Bezirk",
};

const dateTime = new Intl.DateTimeFormat("de-DE", { dateStyle: "medium", timeStyle: "short" });

export function formatDateTime(iso: string | undefined): string {
  return iso ? dateTime.format(new Date(iso)) : "–";
}
