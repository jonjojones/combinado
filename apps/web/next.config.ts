import type { NextConfig } from "next";

const config: NextConfig = {
  agentRules: false,
  poweredByHeader: false,
  // The development server otherwise prints action arguments: emails and codes.
  logging: { serverFunctions: false },
  transpilePackages: ["@agreements/api-client"],
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "Referrer-Policy", value: "no-referrer" },
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "Content-Security-Policy", value: "frame-ancestors 'none'; base-uri 'self'; object-src 'none'; form-action 'self'" },
        ],
      },
      // With no-referrer, browsers post plain forms with "Origin: null", which the server action's
      // cross-site check refuses. These routes carry no secret in their URL. Invitation routes do,
      // so they keep no-referrer: never widen this list to them.
      { source: "/", headers: [{ key: "Referrer-Policy", value: "same-origin" }] },
      { source: "/entrar/:path*", headers: [{ key: "Referrer-Policy", value: "same-origin" }] },
      { source: "/sw.js", headers: [{ key: "Cache-Control", value: "no-cache" }] },
    ];
  },
};

export default config;
