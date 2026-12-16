// Secure by default. Plain HTTP exists only for local development, which opts out by name.
export function cookieSettings(env: Record<string, string | undefined> = process.env) {
  const secure = env.WEB_INSECURE_LOCAL_COOKIE !== "1";
  const prefix = secure ? "__Host-" : "";
  return {
    session: `${prefix}session`,
    challenge: `${prefix}sign-in`,
    options: { httpOnly: true, secure, sameSite: "lax", path: "/" },
  } as const;
}

/** The challenge stays out of the URL, where history and proxies would record it. */
export function parseChallenge(value: string | undefined): { id: string; minutes: number } | undefined {
  const match = /^([0-9a-f-]{36})\.(\d{1,2})$/.exec(value ?? "");
  return match ? { id: match[1], minutes: Number(match[2]) } : undefined;
}
