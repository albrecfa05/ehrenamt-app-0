import "@fontsource/roboto/400.css";
import "@fontsource/roboto/500.css";
import "@fontsource/roboto/700.css";

import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { hasErrorCode } from "./api/errors";
import { Providers } from "./app/Providers";
import { createAppRouter } from "./app/router";
import { meQueryKey } from "./features/auth/session";

// An expired session or a pending password change can surface on any request; route centrally instead of per page.
function onApiError(err: unknown) {
  if (hasErrorCode(err, "unauthenticated")) {
    queryClient.setQueryData(meQueryKey, null);
    void router.navigate({ to: "/anmelden" });
  } else if (hasErrorCode(err, "password_change_required")) {
    void router.navigate({ to: "/passwort" });
  }
}

const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: onApiError }),
  mutationCache: new MutationCache({ onError: onApiError }),
  defaultOptions: { queries: { retry: (count, err) => !("code" in Object(err)) && count < 2 } },
});
const router = createAppRouter(queryClient);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Providers queryClient={queryClient}>
      <RouterProvider router={router} />
    </Providers>
  </StrictMode>,
);
