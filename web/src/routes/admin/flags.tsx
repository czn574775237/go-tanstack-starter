import { createFileRoute } from "@tanstack/react-router";
import { api } from "@/lib/api";
import { useApiResource } from "@/lib/use-api-resource";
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
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

export const Route = createFileRoute("/admin/flags")({
  component: FlagsPage,
});

function FlagsPage() {
  const flags = useApiResource(() =>
    api.admin.flags().then((result) => result.data),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Feature flags"
        description="Flag state from GET /api/v1/admin/flags."
      />
      <Card>
        <CardHeader>
          <CardTitle>Flags</CardTitle>
          <CardDescription>
            Read-only view; flag updates are owned by the API.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {flags.loading ? (
            <div className="space-y-2">
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
            </div>
          ) : flags.error ? (
            <ErrorNote message={flags.error} onRetry={flags.reload} />
          ) : flags.data?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Key</TableHead>
                  <TableHead>State</TableHead>
                  <TableHead>Description</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {flags.data.map((flag) => (
                  <TableRow key={flag.key}>
                    <TableCell className="font-mono text-sm">
                      {flag.key}
                    </TableCell>
                    <TableCell>
                      <Badge variant={flag.enabled ? "success" : "outline"}>
                        {flag.enabled ? "enabled" : "disabled"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {flag.description ?? "—"}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="py-8 text-center text-sm text-muted-foreground">
              No flags configured.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
