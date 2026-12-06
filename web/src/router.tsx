import { createRouter } from "@tanstack/react-router";
import { onSessionExpired } from "./lib/api/client";
import { routeTree } from "./routeTree.gen";
export type AppRouter = ReturnType<typeof getRouter>;

export function getRouter() {
  const router = createRouter({
    routeTree,
    defaultPreload: "intent",
    scrollRestoration: true,
  });
  onSessionExpired(() => {
    void router.navigate({ to: "/login", replace: true });
  });

  return router;
}

declare module "@tanstack/react-router" {
  interface Register {
    router: AppRouter;
  }
}
