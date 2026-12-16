import { describe, expect, it } from "vitest";
import config from "../next.config";

describe("headers", () => {
  it("relaxes the referrer only for sign-in forms, never for secret links or cross-site", async () => {
    const policy = new Map<string, string>();
    for (const { source, headers } of await config.headers!()) {
      for (const { key, value } of headers) if (key === "Referrer-Policy") policy.set(source, value);
    }
    expect(Object.fromEntries(policy)).toEqual({
      "/:path*": "no-referrer",
      "/": "same-origin",
      "/entrar/:path*": "same-origin",
    });
  });

  it("never accepts another origin for server actions", () => {
    expect(config.experimental?.serverActions?.allowedOrigins).toBeUndefined();
    expect(config.logging).toMatchObject({ serverFunctions: false });
  });
});
