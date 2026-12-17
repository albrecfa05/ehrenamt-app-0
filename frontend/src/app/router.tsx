import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, createRoute, createRouter, Outlet, redirect, type RouterHistory } from "@tanstack/react-router";

import { getSetupStatusOptions } from "../api/gen/@tanstack/react-query.gen";
import { AuditPage } from "../features/audit/AuditPage";
import { AreasPage } from "../features/areas/AreasPage";
import { ChangePasswordPage } from "../features/auth/ChangePasswordPage";
import { LoginPage } from "../features/auth/LoginPage";
import { meQueryOptions } from "../features/auth/session";
import { SetupPage } from "../features/auth/SetupPage";
import { HomePage } from "../features/home/HomePage";
import { UsersPage } from "../features/users/UsersPage";
import { AppShell } from "./AppShell";

type RouterContext = { queryClient: QueryClient };

const rootRoute = createRootRouteWithContext<RouterContext>()({ component: Outlet });

const setupRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/einrichtung",
  component: SetupPage,
  beforeLoad: async ({ context }) => {
    const status = await context.queryClient.fetchQuery(getSetupStatusOptions());
    if (!status.required) {
      throw redirect({ to: "/" });
    }
  },
});

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/anmelden",
  component: LoginPage,
  validateSearch: (search: Record<string, unknown>): { redirect?: string } =>
    typeof search.redirect === "string" ? { redirect: search.redirect } : {},
  beforeLoad: async ({ context }) => {
    if (await context.queryClient.ensureQueryData(meQueryOptions)) {
      throw redirect({ to: "/" });
    }
  },
});

const authedRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: "authed",
  component: AppShell,
  beforeLoad: async ({ context, location }) => {
    const me = await context.queryClient.ensureQueryData(meQueryOptions);
    if (!me) {
      const status = await context.queryClient.fetchQuery(getSetupStatusOptions());
      if (status.required) {
        throw redirect({ to: "/einrichtung" });
      }
      throw redirect({ to: "/anmelden", search: { redirect: location.href } });
    }
    if (me.user.mustChangePassword && location.pathname !== "/passwort") {
      throw redirect({ to: "/passwort" });
    }
    return { me };
  },
});

const adminOnly = ({ context }: { context: RouterContext & { me: { user: { role: string } } } }) => {
  if (context.me.user.role !== "admin") {
    throw redirect({ to: "/" });
  }
};

const routeTree = rootRoute.addChildren([
  setupRoute,
  loginRoute,
  authedRoute.addChildren([
    createRoute({ getParentRoute: () => authedRoute, path: "/", component: HomePage }),
    createRoute({ getParentRoute: () => authedRoute, path: "/bereiche", component: AreasPage }),
    createRoute({ getParentRoute: () => authedRoute, path: "/passwort", component: ChangePasswordPage }),
    createRoute({ getParentRoute: () => authedRoute, path: "/konten", component: UsersPage, beforeLoad: adminOnly }),
    createRoute({ getParentRoute: () => authedRoute, path: "/protokoll", component: AuditPage, beforeLoad: adminOnly }),
  ]),
]);

export function createAppRouter(queryClient: QueryClient, history?: RouterHistory) {
  return createRouter({ routeTree, history, context: { queryClient }, defaultPreload: "intent" });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof createAppRouter>;
  }
}
