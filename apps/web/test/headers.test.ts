import { describe, expect, it } from "vitest";
import config from "../next.config";

describe("headers", () => {
  it("relaxes the referrer only for forms without secrets in their URL, never for share links", async () => {
    const policy = new Map<string, string>();
    for (const { source, headers } of await config.headers!()) {
      for (const { key, value } of headers) if (key === "Referrer-Policy") policy.set(source, value);
    }
    expect(Object.fromEntries(policy)).toEqual({
      "/:path*": "no-referrer",
      "/": "same-origin",
      "/entrar/:path*": "same-origin",
      "/acordos/:path*": "same-origin",
      "/convite": "same-origin",
      "/convite/:path*": "same-origin",
    });
    // The share link itself carries the token: it must keep no-referrer.
    expect([...policy.keys()].some((source) => source.startsWith("/c/"))).toBe(false);
  });

  it("never accepts another origin for server actions", () => {
    expect(config.experimental?.serverActions?.allowedOrigins).toBeUndefined();
    expect(config.logging).toMatchObject({ serverFunctions: false });
  });
});
