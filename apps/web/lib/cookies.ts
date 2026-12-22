// Secure by default. Plain HTTP exists only for local development, which opts out by name.
export function cookieSettings(env: Record<string, string | undefined> = process.env) {
  const secure = env.WEB_INSECURE_LOCAL_COOKIE !== "1";
  const prefix = secure ? "__Host-" : "";
  return {
    session: `${prefix}session`,
    challenge: `${prefix}sign-in`,
    // The invitation token, moved out of the URL as soon as a link is opened.
    invitation: `${prefix}invitation`,
    // A new share link, kept for a few minutes so the creator can copy it once.
    shareLink: `${prefix}share-link`,
    options: { httpOnly: true, secure, sameSite: "lax", path: "/" },
  } as const;
}

/** The challenge stays out of the URL, where history and proxies would record it. */
export function parseChallenge(value: string | undefined): { id: string; minutes: number } | undefined {
  const match = /^([0-9a-f-]{36})\.(\d{1,2})$/.exec(value ?? "");
  return match ? { id: match[1], minutes: Number(match[2]) } : undefined;
}

/** "agreement-id.token": the share link belongs to one agreement. */
export function parseShareLink(value: string | undefined): { id: string; token: string } | undefined {
  const match = /^([0-9a-f-]{36})\.([A-Za-z0-9_-]{43})$/.exec(value ?? "");
  return match ? { id: match[1], token: match[2] } : undefined;
}

export function isInvitationToken(value: string | undefined): value is string {
  return /^[A-Za-z0-9_-]{43}$/.test(value ?? "");
}
