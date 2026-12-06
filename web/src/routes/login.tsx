import { useState, type FormEvent } from "react";
import { createFileRoute, redirect, useNavigate } from "@tanstack/react-router";
import { KeyRound, Mail } from "lucide-react";
import { api } from "@/lib/api";
import { ApiError } from "@/lib/api/client";
import type { FieldErrors } from "@/lib/api/types";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export const Route = createFileRoute("/login")({
  beforeLoad: () => {
    if (api.auth.hasToken()) throw redirect({ to: "/admin" });
  },
  component: LoginPage,
});

function LoginPage() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [fields, setFields] = useState<FieldErrors>({});
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(true);
    setError(null);
    setFields({});
    try {
      await api.auth.login(email, password);
      await navigate({ to: "/admin" });
    } catch (cause) {
      if (cause instanceof ApiError) {
        setFields(cause.fields);
        setError(cause.message);
      } else {
        setError(cause instanceof Error ? cause.message : "Sign-in failed");
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-muted/40 px-4 py-12">
      <div className="w-full max-w-md">
        <div className="mb-8 flex items-center gap-3">
          <div className="flex size-10 items-center justify-center rounded-card bg-primary text-primary-foreground">
            <KeyRound className="size-5" />
          </div>
          <div>
            <p className="font-semibold">Go + TanStack Starter</p>
            <p className="text-sm text-muted-foreground">Operations console</p>
          </div>
        </div>
        <Card>
          <CardHeader>
            <CardTitle className="text-xl">Sign in</CardTitle>
            <CardDescription>
              Use an account created by the Go API. The refresh token stays in
              an httpOnly cookie.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form className="space-y-4" onSubmit={onSubmit} noValidate>
              <div className="space-y-2">
                <Label htmlFor="email">Email</Label>
                <div className="relative">
                  <Mail className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                  <Input
                    id="email"
                    type="email"
                    autoComplete="username"
                    className="pl-9"
                    value={email}
                    onChange={(event) => setEmail(event.target.value)}
                    aria-invalid={Boolean(fields.email?.length)}
                    aria-describedby={fields.email ? "email-error" : undefined}
                  />
                </div>
                {fields.email?.map((message) => (
                  <p
                    key={message}
                    id="email-error"
                    className="text-sm text-destructive"
                  >
                    {message}
                  </p>
                ))}
              </div>
              <div className="space-y-2">
                <Label htmlFor="password">Password</Label>
                <div className="relative">
                  <KeyRound className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                  <Input
                    id="password"
                    type="password"
                    autoComplete="current-password"
                    className="pl-9"
                    value={password}
                    onChange={(event) => setPassword(event.target.value)}
                    aria-invalid={Boolean(fields.password?.length)}
                    aria-describedby={
                      fields.password ? "password-error" : undefined
                    }
                  />
                </div>
                {fields.password?.map((message) => (
                  <p
                    key={message}
                    id="password-error"
                    className="text-sm text-destructive"
                  >
                    {message}
                  </p>
                ))}
              </div>
              {error && !Object.keys(fields).length ? (
                <p
                  role="alert"
                  className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive"
                >
                  {error}
                </p>
              ) : null}
              <Button type="submit" className="w-full" disabled={submitting}>
                {submitting ? "Signing in…" : "Sign in"}
              </Button>
            </form>
          </CardContent>
        </Card>
        <p className="mt-6 text-center text-xs text-muted-foreground">
          <a className="underline underline-offset-4" href="/demo">
            View the API data demo
          </a>
        </p>
      </div>
    </div>
  );
}
