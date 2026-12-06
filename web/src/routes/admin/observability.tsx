import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRight, Fingerprint, ScrollText } from "lucide-react";
import { PageHeader } from "@/components/admin/page-header";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export const Route = createFileRoute("/admin/observability")({
  component: ObservabilityPage,
});

const logFields = [
  "request_id",
  "method",
  "path",
  "status",
  "duration",
  "user_id",
  "trace_id",
  "client_ip",
];

const sampleLog = `{
  "level": "info",
  "msg": "request",
  "request_id": "req_01J…",
  "method": "GET",
  "path": "/api/v1/admin/metrics",
  "status": 200,
  "duration": "8.4ms",
  "user_id": "usr_01J…",
  "trace_id": "4bf92f3577b34da6…",
  "client_ip": "127.0.0.1"
}`;

function ObservabilityPage() {
  return (
    <div className="space-y-6">
      <PageHeader
        title="Logs & traces"
        description="Entry point for the Go access log and OpenTelemetry trace pipeline."
      />
      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <ScrollText className="size-4 text-muted-foreground" />
              <CardTitle>Structured access log</CardTitle>
            </div>
            <CardDescription>
              One JSON object per request, with no passwords or tokens.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex flex-wrap gap-2">
              {logFields.map((field) => (
                <Badge key={field} variant="secondary" className="font-mono">
                  {field}
                </Badge>
              ))}
            </div>
            <pre className="overflow-x-auto rounded-card bg-muted p-4 text-xs leading-relaxed">
              {sampleLog}
            </pre>
            <p className="text-xs text-muted-foreground">
              Example shape only — the live log stream is emitted by the Go
              process.
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Fingerprint className="size-4 text-muted-foreground" />
              <CardTitle>Trace headers</CardTitle>
            </div>
            <CardDescription>
              Every API response carries X-Request-Id and X-Trace-Id; the typed
              client exposes both on each result.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2 text-sm">
              <p>
                <code className="rounded bg-muted px-1.5 py-0.5">
                  X-Request-Id
                </code>{" "}
                — correlates a single HTTP request with its access log line.
              </p>
              <p>
                <code className="rounded bg-muted px-1.5 py-0.5">
                  X-Trace-Id
                </code>{" "}
                — correlates the request with the OTel span tree (HTTP, DB,
                cache, queue).
              </p>
            </div>
            <Button asChild variant="outline" size="sm">
              <Link to="/demo">
                Inspect live headers
                <ArrowRight />
              </Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
