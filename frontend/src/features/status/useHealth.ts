import { useQuery } from "@tanstack/react-query";

export type Health = {
  status: "ok" | "degraded";
  database: "ok" | "unreachable";
};

// 503 carries a valid health body (database down); only transport errors mean the backend is unreachable.
async function fetchHealth(): Promise<Health> {
  const res = await fetch("/api/health", { headers: { Accept: "application/json" } });
  if (res.status !== 200 && res.status !== 503) {
    throw new Error(`health check failed with ${res.status}`);
  }
  return (await res.json()) as Health;
}

export function useHealth() {
  return useQuery({
    queryKey: ["health"],
    queryFn: fetchHealth,
    refetchInterval: 10_000,
    retry: false,
  });
}
