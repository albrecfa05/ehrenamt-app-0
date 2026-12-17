import { queryOptions, useSuspenseQuery } from "@tanstack/react-query";

import { getMe, type Me } from "../../api/gen";

export const meQueryKey = ["me"] as const;

// Resolves to null instead of failing when nobody is signed in, so routes can redirect to the login.
export const meQueryOptions = queryOptions({
  queryKey: meQueryKey,
  queryFn: async (): Promise<Me | null> => {
    const { data, error, response } = await getMe();
    if (response?.status === 401) {
      return null;
    }
    if (error || !data) {
      throw error ?? new Error("GET /api/auth/me failed");
    }
    return data;
  },
  staleTime: 60_000,
});

export function useMe(): Me {
  const { data } = useSuspenseQuery(meQueryOptions);
  if (!data) {
    throw new Error("useMe used outside an authenticated route");
  }
  return data;
}
