import { useQuery } from "@tanstack/react-query";

import { getJson } from "../../api/client";

export type Health = {
  status: "ok" | "degraded";
  database: "ok" | "unreachable";
};

export function useHealth() {
  return useQuery({
    queryKey: ["health"],
    queryFn: () => getJson<Health>("/health"),
    refetchInterval: 10_000,
    retry: false,
  });
}
