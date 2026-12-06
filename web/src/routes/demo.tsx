import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { Braces, Play } from "lucide-react";
import { ApiError, request } from "@/lib/api/client";
import { PageHeader } from "@/components/admin/page-header";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ErrorNote } from "@/components/admin/error-note";

export const Route = createFileRoute("/demo")({
  component: DemoPage,
});

const endpoints = [
  { path: "/auth/me", label: "Current user" },
  { path: "/admin/metrics", label: "Metrics" },
  { path: "/admin/flags", label: "Feature flags" },
] as const;

type DemoPath = (typeof endpoints)[number]["path"];

interface DemoResult {
  path: DemoPath;
  data: unknown;
  requestId?: string;
  traceId?: string;
}

function DemoPage() {
  const [path, setPath] = useState<DemoPath>("/auth/me");
  const [result, setResult] = useState<DemoResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function send() {
    setLoading(true);
    setError(null);
    setResult(null);
    try {
      const response = await request<unknown>(path);
      setResult({ path, ...response });
    } catch (cause) {
      if (cause instanceof ApiError) {
        const fields = Object.entries(cause.fields)
          .map(([field, messages]) => `${field}: ${messages.join(", ")}`)
          .join(" · ");
        setError(
          [cause.message, fields, cause.traceId && `trace ${cause.traceId}`]
            .filter(Boolean)
            .join(" — "),
        );
      } else {
        setError(cause instanceof Error ? cause.message : "Unexpected error");
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto w-full max-w-4xl space-y-6 p-4 sm:p-8">
      <PageHeader
        title="API data demo"
        description="Calls the same-origin /api/v1 client and shows the envelope plus trace headers."
      />
      <Card>
        <CardHeader>
          <div className="flex items-center gap-2">
            <Braces className="size-4 text-muted-foreground" />
            <CardTitle>Typed request</CardTitle>
          </div>
          <CardDescription>
            A 401 triggers one refresh through the httpOnly cookie, then the
            request is retried.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-wrap gap-2">
            {endpoints.map((endpoint) => (
              <Button
                key={endpoint.path}
                variant={path === endpoint.path ? "default" : "outline"}
                size="sm"
                onClick={() => setPath(endpoint.path)}
              >
                {endpoint.label}
              </Button>
            ))}
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <code className="rounded-card border bg-muted px-3 py-2 text-sm">
              GET {path}
            </code>
            <Button onClick={send} disabled={loading}>
              <Play />
              {loading ? "Sending…" : "Send request"}
            </Button>
          </div>
          {error ? <ErrorNote message={error} /> : null}
          {result ? (
            <div className="space-y-3">
              <dl className="grid gap-2 text-sm sm:grid-cols-2">
                <div>
                  <dt className="text-muted-foreground">X-Request-Id</dt>
                  <dd className="font-mono">
                    {result.requestId ?? "not provided"}
                  </dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">X-Trace-Id</dt>
                  <dd className="font-mono">
                    {result.traceId ?? "not provided"}
                  </dd>
                </div>
              </dl>
              <pre className="max-h-96 overflow-auto rounded-card bg-muted p-4 text-xs leading-relaxed">
                {JSON.stringify(result.data, null, 2)}
              </pre>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
