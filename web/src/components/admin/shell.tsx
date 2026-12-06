import { useState } from "react";
import {
  Link,
  Outlet,
  useNavigate,
  useRouteContext,
  useRouter,
} from "@tanstack/react-router";
import {
  Activity,
  Braces,
  Flag,
  LayoutDashboard,
  LogOut,
  Menu,
  ScrollText,
  Users,
  Workflow,
  Zap,
} from "lucide-react";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { ThemeToggle } from "@/components/theme";
import { cn } from "@/lib/utils";

const navItems = [
  { to: "/admin", label: "Overview", icon: LayoutDashboard, exact: true },
  { to: "/admin/users", label: "Users", icon: Users, exact: false },
  { to: "/admin/jobs", label: "Jobs", icon: Zap, exact: false },
  { to: "/admin/workflows", label: "Workflows", icon: Workflow, exact: false },
  { to: "/admin/flags", label: "Feature flags", icon: Flag, exact: false },
  {
    to: "/admin/observability",
    label: "Logs & traces",
    icon: ScrollText,
    exact: false,
  },
] as const;

export function AdminShell() {
  const { roles } = useRouteContext({ from: "/admin" });
  const isAdmin = roles.includes("admin");
  const [menuOpen, setMenuOpen] = useState(false);
  const navigate = useNavigate();
  const router = useRouter();

  async function signOut() {
    await api.auth.logout();
    await navigate({ to: "/login", replace: true });
    await router.invalidate();
  }

  return (
    <>
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-50 focus:rounded-md focus:bg-card focus:px-4 focus:py-2 focus:text-sm focus:shadow-md"
      >
        Skip to content
      </a>
      <div className="min-h-screen lg:grid lg:grid-cols-[15rem_minmax(0,1fr)]">
        <aside
          className={cn(
            "border-b bg-card lg:min-h-screen lg:border-b-0 lg:border-r",
            menuOpen ? "block" : "hidden lg:block",
          )}
        >
          <div className="flex h-16 items-center gap-2.5 border-b px-5">
            <div className="flex size-8 items-center justify-center rounded-md bg-primary text-primary-foreground">
              <Activity className="size-4" />
            </div>
            <div className="leading-tight">
              <p className="text-sm font-semibold">Go + TanStack</p>
              <p className="text-xs text-muted-foreground">Operations</p>
            </div>
          </div>
          <nav aria-label="Admin" className="space-y-1 p-3">
            {(isAdmin ? navItems : []).map(
              ({ to, label, icon: Icon, exact }) => (
                <Link
                  key={to}
                  to={to}
                  activeOptions={{ exact }}
                  activeProps={{
                    className: "bg-accent text-accent-foreground",
                  }}
                  onClick={() => setMenuOpen(false)}
                  className="flex h-10 items-center gap-3 rounded-md px-3 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                >
                  <Icon className="size-4" />
                  {label}
                </Link>
              ),
            )}
            <div className="my-3 border-t" />
            <Link
              to="/demo"
              onClick={() => setMenuOpen(false)}
              activeProps={{ className: "bg-accent text-accent-foreground" }}
              className="flex h-10 items-center gap-3 rounded-md px-3 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            >
              <Braces className="size-4" />
              API demo
            </Link>
          </nav>
        </aside>

        <div className="flex min-w-0 flex-col">
          <header className="sticky top-0 z-20 flex h-16 items-center gap-3 border-b bg-background/95 px-4 backdrop-blur sm:px-6">
            <Button
              variant="ghost"
              size="icon"
              className="lg:hidden"
              aria-label={menuOpen ? "Close menu" : "Open menu"}
              aria-expanded={menuOpen}
              onClick={() => setMenuOpen((open) => !open)}
            >
              <Menu />
            </Button>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-medium">Console</p>
              <p className="truncate text-xs text-muted-foreground">
                Same-origin API at /api/v1 · trace headers on every response
              </p>
            </div>
            <ThemeToggle />
            <Button
              variant="outline"
              size="sm"
              aria-label="Sign out"
              onClick={signOut}
            >
              <LogOut />
              <span className="hidden sm:inline">Sign out</span>
            </Button>
          </header>
          <main
            id="main"
            className="mx-auto w-full max-w-7xl flex-1 space-y-6 p-4 sm:p-6 lg:p-8"
          >
            {isAdmin ? (
              <Outlet />
            ) : (
              <div
                role="alert"
                className="rounded-card border px-6 py-10 text-center"
              >
                <h1 className="text-xl font-semibold">No admin access</h1>
                <p className="mt-2 text-sm text-muted-foreground">
                  Your account does not have the admin role. Ask an owner for
                  access.
                </p>
              </div>
            )}
          </main>
        </div>
      </div>
    </>
  );
}
