import { describe, expect, it } from "vitest";
import ok from "../../../packages/shared/fixtures/health.ok.json";
import degraded from "../../../packages/shared/fixtures/health.degraded.json";
import { loadHealth } from "../lib/health";

const answer = (status: number, body: unknown) =>
  (async () => new Response(JSON.stringify(body), { status })) as typeof fetch;

describe("loadHealth", () => {
  it("decodes the shared fixtures", async () => {
    expect(await loadHealth("http://api.test", answer(200, ok))).toEqual({ kind: "ok", version: ok.version });
    expect(await loadHealth("http://api.test", answer(503, degraded))).toEqual({
      kind: "degraded",
      version: degraded.version,
    });
  });

  it("fails closed on unexpected answers", async () => {
    const down = (async () => {
      throw new Error("offline");
    }) as typeof fetch;
    for (const request of [answer(500, ok), answer(200, { status: "ok" }), down]) {
      expect(await loadHealth("http://api.test", request)).toEqual({ kind: "unreachable" });
    }
  });
});
