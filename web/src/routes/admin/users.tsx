import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { api } from "@/lib/api";
import { useApiResource } from "@/lib/use-api-resource";
import { formatDate, statusVariant } from "@/lib/display";
import { PageHeader } from "@/components/admin/page-header";
import { ErrorNote } from "@/components/admin/error-note";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { AdminUser } from "@/lib/api/types";

function rolesOf(user: AdminUser): string[] {
  const roles: unknown = user.roles;
  return typeof roles === "string"
    ? (JSON.parse(roles) as string[])
    : ((roles as string[] | undefined) ?? []);
}
export const Route = createFileRoute("/admin/users")({
  component: UsersPage,
  errorComponent: ({ error, reset }) => (
    <ErrorNote
      message={error instanceof Error ? error.message : "Unexpected error"}
      onRetry={reset}
    />
  ),
});

function UsersPage() {
  const [query, setQuery] = useState("");
  const users = useApiResource(() =>
    api.admin.users().then((result) => result.data),
  );
  const filtered = users.data?.filter((user) =>
    `${user.email} ${user.name ?? ""}`
      .toLowerCase()
      .includes(query.toLowerCase()),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Users"
        description="Accounts returned by GET /api/v1/admin/users."
      />
      <Card>
        <CardHeader>
          <CardTitle>All accounts</CardTitle>
          <CardDescription>Search by email or name.</CardDescription>
          <Input
            aria-label="Search users"
            className="mt-2 max-w-sm"
            placeholder="Search users…"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
        </CardHeader>
        <CardContent>
          {users.loading ? (
            <div className="space-y-2">
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
            </div>
          ) : users.error ? (
            <ErrorNote message={users.error} onRetry={users.reload} />
          ) : filtered?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Email</TableHead>
                  <TableHead>Roles</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Created</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {filtered.map((user) => (
                  <TableRow key={user.id}>
                    <TableCell className="font-medium">
                      {user.name ?? "—"}
                    </TableCell>
                    <TableCell>{user.email}</TableCell>
                    <TableCell>
                      <div className="flex flex-wrap gap-1">
                        {rolesOf(user).map((role) => (
                          <Badge key={role} variant="secondary">
                            {role}
                          </Badge>
                        ))}
                      </div>
                    </TableCell>
                    <TableCell>
                      {user.status ? (
                        <Badge variant={statusVariant(user.status)}>
                          {user.status}
                        </Badge>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                    <TableCell className="tabular text-muted-foreground">
                      {formatDate(user.created_at)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="py-8 text-center text-sm text-muted-foreground">
              No accounts match this search.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
