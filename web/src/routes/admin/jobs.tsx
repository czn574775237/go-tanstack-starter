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

export const Route = createFileRoute("/admin/jobs")({
  component: JobsPage,
});

function JobsPage() {
  const jobs = useApiResource(() =>
    api.admin.jobs().then((result) => result.data),
  );
  const failed = useApiResource(() =>
    api.admin.failedJobs().then((result) => result.data),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Jobs"
        description="Queue state from /admin/jobs and /admin/jobs/failed."
      />
      <Card>
        <CardHeader>
          <CardTitle>Queued and running</CardTitle>
          <CardDescription>
            Current work in the database-backed queue.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {jobs.loading ? (
            <Skeleton className="h-24 w-full" />
          ) : jobs.error ? (
            <ErrorNote message={jobs.error} onRetry={jobs.reload} />
          ) : jobs.data?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Job</TableHead>
                  <TableHead>Queue</TableHead>
                  <TableHead>Attempts</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Created</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {jobs.data.map((job) => (
                  <TableRow key={job.id}>
                    <TableCell className="font-medium">
                      {job.name ?? `#${job.id}`}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {job.queue ?? "—"}
                    </TableCell>
                    <TableCell className="tabular">
                      {job.attempts ?? 0}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusVariant(job.status)}>
                        {job.status ?? "queued"}
                      </Badge>
                    </TableCell>
                    <TableCell className="tabular text-muted-foreground">
                      {formatDate(job.created_at)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="py-8 text-center text-sm text-muted-foreground">
              No queued jobs.
            </p>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Failed jobs</CardTitle>
          <CardDescription>
            Failures retained for inspection and retry.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {failed.loading ? (
            <Skeleton className="h-24 w-full" />
          ) : failed.error ? (
            <ErrorNote message={failed.error} onRetry={failed.reload} />
          ) : failed.data?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Job</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Error</TableHead>
                  <TableHead>Failed at</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {failed.data.map((job) => (
                  <TableRow key={job.id}>
                    <TableCell className="font-medium">
                      {job.name ?? `#${job.id}`}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusVariant(job.status ?? "failed")}>
                        {job.status ?? "failed"}
                      </Badge>
                    </TableCell>
                    <TableCell className="max-w-md truncate text-muted-foreground">
                      {job.error ?? "—"}
                    </TableCell>
                    <TableCell className="tabular text-muted-foreground">
                      {formatDate(job.created_at)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className="py-8 text-center text-sm text-muted-foreground">
              No failed jobs.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
