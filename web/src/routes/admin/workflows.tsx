import { createFileRoute } from "@tanstack/react-router";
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
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

export const Route = createFileRoute("/admin/workflows")({
  component: WorkflowsPage,
});

function WorkflowsPage() {
  const workflows = useApiResource(() =>
    api.admin.workflows().then((result) => result.data),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Workflows"
        description="Durable workflow runs from GET /api/v1/admin/workflows."
      />
      <Card>
        <CardHeader>
          <CardTitle>Recent runs</CardTitle>
          <CardDescription>
            Step count and current state for each workflow.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {workflows.loading ? (
            <div className="space-y-2">
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
            </div>
          ) : workflows.error ? (
            <ErrorNote message={workflows.error} onRetry={workflows.reload} />
          ) : workflows.data?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Workflow</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Steps</TableHead>
                  <TableHead>Updated</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {workflows.data.map((workflow) => (
                  <TableRow key={workflow.id}>
                    <TableCell className="font-medium">
                      {workflow.name ?? `Workflow #${workflow.id}`}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusVariant(workflow.status)}>
                        {workflow.status ?? "unknown"}
                      </Badge>
                    </TableCell>
                    <TableCell className="tabular">
                      {Array.isArray(workflow.steps)
                        ? workflow.steps.length
                        : (workflow.steps ?? "—")}
                    </TableCell>
                    <TableCell className="tabular text-muted-foreground">
                      {formatDate(workflow.updated_at)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="py-8 text-center text-sm text-muted-foreground">
              No workflow runs recorded yet.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
