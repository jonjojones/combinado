import { getGetHealthUrl, type Health } from "@agreements/api-client";

export type HealthState =
  | { kind: "ok" | "degraded"; version: string }
  | { kind: "unreachable" };

function isHealth(value: unknown): value is Health {
  if (typeof value !== "object" || value === null) return false;
  const body = value as Record<string, unknown>;
  return (
    (body.status === "ok" || body.status === "degraded") &&
    (body.database === "up" || body.database === "down") &&
    typeof body.version === "string"
  );
}

export async function loadHealth(baseUrl: string, request: typeof fetch = fetch): Promise<HealthState> {
  try {
    const response = await request(new URL(getGetHealthUrl(), baseUrl), {
      cache: "no-store",
      signal: AbortSignal.timeout(4000),
    });
    if (response.status !== 200 && response.status !== 503) return { kind: "unreachable" };
    const body: unknown = await response.json();
    return isHealth(body) ? { kind: body.status, version: body.version } : { kind: "unreachable" };
  } catch {
    // Never log the error: URLs and bodies can carry private data.
    return { kind: "unreachable" };
  }
}
