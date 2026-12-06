import { createFileRoute, Link } from "@tanstack/react-router";
import {
  AlertTriangle,
  ArrowRight,
  Clock3,
  RefreshCw,
  Activity,
} from "lucide-react";
import { api } from "@/lib/api";
import { useApiResource } from "@/lib/use-api-resource";
import { formatDate, formatNumber, statusVariant } from "@/lib/display";
import { PageHeader } from "@/components/admin/page-header";
import { ErrorNote } from "@/components/admin/error-note";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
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

export const Route = createFileRoute("/admin/")({
  component: DashboardPage,
});

function DashboardPage() {
  const metrics = useApiResource(() =>
    api.admin.metrics().then((result) => result.data),
  );
  const failed = useApiResource(() =>
    api.admin.failedJobs().then((result) => result.data),
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Overview"
        description="Live values from the Go API at /api/v1/admin/metrics."
        actions={
          <Button variant="outline" size="sm" onClick={metrics.reload}>
            <RefreshCw />
            Refresh metrics
          </Button>
        }
      />

      <section aria-label="Key metrics" className="grid gap-4 sm:grid-cols-3">
        <MetricCard
          icon={Activity}
          label="Requests"
          value={metrics.data ? formatNumber(metrics.data.requests) : null}
          loading={metrics.loading}
          hint="Total requests recorded by the API"
        />
        <MetricCard
          icon={AlertTriangle}
          label="Error rate"
          value={metrics.data ? `${metrics.data.error_rate.toFixed(2)}%` : null}
          loading={metrics.loading}
          hint="Percentage of failed responses"
        />
        <MetricCard
          icon={Clock3}
          label="P95 latency"
          value={metrics.data ? `${Math.round(metrics.data.p95_ms)} ms` : null}
          loading={metrics.loading}
          hint="95th percentile response time"
        />
      </section>
      {metrics.error ? (
        <ErrorNote message={metrics.error} onRetry={metrics.reload} />
      ) : null}

      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-4">
          <div>
            <CardTitle>Failed jobs</CardTitle>
            <CardDescription>
              Recent failures from the queue's failed_jobs table.
            </CardDescription>
          </div>
          <Button asChild variant="ghost" size="sm">
            <Link to="/admin/jobs">
              All jobs
              <ArrowRight />
            </Link>
          </Button>
        </CardHeader>
        <CardContent>
          {failed.loading ? (
            <div className="space-y-2">
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
            </div>
          ) : failed.error ? (
            <ErrorNote message={failed.error} onRetry={failed.reload} />
          ) : failed.data?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Job</TableHead>
                  <TableHead>Queue</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Failed at</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {failed.data.slice(0, 6).map((job) => (
                  <TableRow key={job.id}>
                    <TableCell className="font-medium">
                      {job.name ?? `#${job.id}`}
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {job.queue ?? "—"}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusVariant(job.status ?? "failed")}>
                        {job.status ?? "failed"}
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
              No failed jobs. The queue is healthy.
            </p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

function MetricCard({
  icon: Icon,
  label,
  value,
  hint,
  loading,
}: {
  icon: typeof Activity;
  label: string;
  value: string | null;
  hint: string;
  loading: boolean;
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <div className="flex items-center justify-between">
          <CardDescription>{label}</CardDescription>
          <Icon className="size-4 text-muted-foreground" />
        </div>
      </CardHeader>
      <CardContent>
        {loading ? (
          <Skeleton className="h-9 w-24" />
        ) : (
          <p className="tabular text-3xl font-semibold tracking-tight">
            {value ?? "—"}
          </p>
        )}
        <p className="mt-2 text-xs text-muted-foreground">{hint}</p>
      </CardContent>
    </Card>
  );
}
