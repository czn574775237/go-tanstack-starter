import { createRouter } from "@tanstack/react-router";
import { routeTree } from "./routeTree.gen";
export type AppRouter = ReturnType<typeof getRouter>;

export function getRouter() {
  return createRouter({
    routeTree,
    defaultPreload: "intent",
    scrollRestoration: true,
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: AppRouter;
  }
}
