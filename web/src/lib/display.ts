import type { BadgeProps } from "@/components/ui/badge";

export function statusVariant(status?: string): BadgeProps["variant"] {
  const value = status?.toLowerCase() ?? "";
  if (["failed", "error", "rejected", "inactive"].includes(value))
    return "destructive";
  if (
    ["done", "completed", "success", "active", "enabled", "succeeded"].includes(
      value,
    )
  )
    return "success";
  if (["running", "processing", "queued", "pending"].includes(value))
    return "secondary";
  return "outline";
}

export function formatNumber(value: number | undefined): string {
  return typeof value === "number"
    ? new Intl.NumberFormat("en-US").format(value)
    : "—";
}

export function formatDate(value: string | undefined): string {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
