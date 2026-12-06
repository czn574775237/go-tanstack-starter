import { createFileRoute, redirect } from "@tanstack/react-router";
import { api } from "@/lib/api";
import { AdminShell } from "@/components/admin/shell";

export const Route = createFileRoute("/admin")({
  beforeLoad: async () => {
    if (!(await api.auth.restore())) {
      throw redirect({ to: "/login", replace: true });
    }
    try {
      const me = await api.auth.me();
      return { roles: me.data.roles ?? [] };
    } catch {
      throw redirect({ to: "/login", replace: true });
    }
  },
  component: AdminShell,
});
