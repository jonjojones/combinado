import {
  getCreateEmailChallengeUrl,
  getCreateSessionUrl,
  getGetSessionUrl,
  getRevokeSessionUrl,
  type Challenge,
  type CreatedSession,
  type Session,
} from "@agreements/api-client";

// Runs only on the web server: the token never reaches browser JavaScript.
// Never log an error from here, because it can carry an email, code or token.

export const authErrors = ["invalid_email", "invalid_code", "too_many_requests", "unavailable", "connection"] as const;
export type AuthError = (typeof authErrors)[number];

export type Result<T> = { ok: true; value: T } | { ok: false; error: AuthError };
export type SessionState = { kind: "signed_out" } | { kind: "signed_in"; session: Session } | { kind: "unknown" };

/** An error from the URL is shown only if it is one we know. */
export function knownError(value: unknown): AuthError | undefined {
  return authErrors.find((error) => error === value);
}

/** Pasted codes often carry spaces or a hyphen. */
export function cleanCode(value: string): string {
  return value.replace(/[\s-]/g, "");
}

const object = (value: unknown): value is Record<string, unknown> => typeof value === "object" && value !== null;

const isChallenge = (body: unknown): body is Challenge =>
  object(body) &&
  typeof body.challenge_id === "string" &&
  typeof body.expires_in_seconds === "number" &&
  typeof body.resend_in_seconds === "number";

const isSession = (body: unknown): body is Session =>
  object(body) &&
  typeof body.account_id === "string" &&
  body.verified_channel === "email" &&
  typeof body.verified_at === "string" &&
  typeof body.expires_at === "string";

const isCreatedSession = (body: unknown): body is CreatedSession =>
  object(body) && typeof body.token === "string" && body.token !== "" && isSession(body.session);

async function post<T>(
  url: URL,
  body: object,
  expected: number,
  valid: (body: unknown) => body is T,
  request: typeof fetch,
): Promise<Result<T>> {
  try {
    const response = await request(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    const answer: unknown = await response.json();
    if (response.status === expected && valid(answer)) return { ok: true, value: answer };
    const code = object(answer) ? answer.code : undefined;
    if (code === "invalid_email" || code === "invalid_code" || code === "too_many_requests") {
      return { ok: false, error: code };
    }
    if (code === "sign_in_unavailable") return { ok: false, error: "unavailable" };
  } catch {
    // Falls through: there is nothing safe to log.
  }
  return { ok: false, error: "connection" };
}

export function startSignIn(base: string, email: string, request: typeof fetch = fetch) {
  return post(new URL(getCreateEmailChallengeUrl(), base), { email }, 202, isChallenge, request);
}

export function finishSignIn(base: string, challengeId: string, code: string, request: typeof fetch = fetch) {
  const body = { challenge_id: challengeId, code: cleanCode(code) };
  return post(new URL(getCreateSessionUrl(), base), body, 201, isCreatedSession, request);
}

export async function loadSession(
  base: string,
  token: string | undefined,
  request: typeof fetch = fetch,
): Promise<SessionState> {
  if (!token) return { kind: "signed_out" };
  try {
    const response = await request(new URL(getGetSessionUrl(), base), {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
      signal: AbortSignal.timeout(4000),
    });
    if (response.status === 401) return { kind: "signed_out" };
    if (response.status === 200) {
      const body: unknown = await response.json();
      if (isSession(body)) return { kind: "signed_in", session: body };
    }
  } catch {
    // An outage must not look like being signed out.
  }
  return { kind: "unknown" };
}

export async function revokeSession(base: string, token: string, request: typeof fetch = fetch): Promise<void> {
  try {
    await request(new URL(getRevokeSessionUrl(), base), {
      method: "DELETE",
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
      signal: AbortSignal.timeout(4000),
    });
  } catch {
    // This browser still forgets the token, and the session expires by itself.
  }
}
