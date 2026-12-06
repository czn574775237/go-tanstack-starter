import { createFileRoute, redirect } from "@tanstack/react-router";
import { api } from "@/lib/api";
import { AdminShell } from "@/components/admin/shell";

export const Route = createFileRoute("/admin")({
  beforeLoad: async () => {
    if (!(await api.auth.restore())) throw redirect({ to: "/login" });
  },
  component: AdminShell,
});
