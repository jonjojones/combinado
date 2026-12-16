import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import { describe, expect, it } from "vitest";

describe("service worker", () => {
  it("stores only the offline page, never tokens, agreements or evidence", async () => {
    const stored: string[] = [];
    const handlers: Record<string, (event: unknown) => void> = {};
    const cache = { add: async (url: string) => void stored.push(url), put: async (url: unknown) => void stored.push(String(url)) };

    runInNewContext(readFileSync(new URL("../public/sw.js", import.meta.url), "utf8"), {
      self: {
        addEventListener: (name: string, handler: (event: unknown) => void) => (handlers[name] = handler),
        skipWaiting: async () => undefined,
        clients: { claim: async () => undefined },
      },
      caches: { open: async () => cache, match: async () => new Response("offline") },
      fetch: async () => new Response("private"),
      Response,
    });

    const pending: Promise<unknown>[] = [];
    handlers.install({ waitUntil: (work: Promise<unknown>) => pending.push(work) });

    let intercepted = 0;
    for (const [url, mode] of [
      ["/i/SECRET-TOKEN", "navigate"],
      ["/v1/agreements/1", "cors"],
      ["/evidence/1.jpg", "no-cors"],
    ]) {
      handlers.fetch({
        request: { url, mode, method: "GET" },
        respondWith: (work: Promise<unknown>) => {
          intercepted++;
          pending.push(work);
        },
      });
    }
    await Promise.all(pending);

    expect(stored).toEqual(["/offline.html"]);
    expect(intercepted).toBe(1);
  });
});
