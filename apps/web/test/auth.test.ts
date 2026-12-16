import { describe, expect, it } from "vitest";
import challenge from "../../../packages/shared/fixtures/auth.challenge.json";
import created from "../../../packages/shared/fixtures/auth.created_session.json";
import invalidCode from "../../../packages/shared/fixtures/error.invalid_code.json";
import session from "../../../packages/shared/fixtures/auth.session.json";
import { finishSignIn, knownError, loadSession, startSignIn } from "../lib/auth";
import { cookieSettings, parseChallenge } from "../lib/cookies";

const base = "http://api.test";
const answer = (status: number, body: unknown) =>
  (async () => new Response(JSON.stringify(body), { status })) as typeof fetch;
const down = (async () => {
  throw new Error("offline");
}) as typeof fetch;

describe("sign-in", () => {
  it("decodes the shared fixtures", async () => {
    expect(await startSignIn(base, "a@example.com", answer(202, challenge))).toEqual({ ok: true, value: challenge });
    expect(await finishSignIn(base, "id", "123456", answer(201, created))).toEqual({ ok: true, value: created });
    expect(await loadSession(base, "token", answer(200, session))).toEqual({ kind: "signed_in", session });
  });

  it("sends the email only in the body and cleans a pasted code", async () => {
    const seen: { url: string; body: string }[] = [];
    const spy = (async (url: URL, init?: RequestInit) => {
      seen.push({ url: String(url), body: String(init?.body) });
      return new Response("{}", { status: 500 });
    }) as typeof fetch;
    await startSignIn(base, "a@example.com", spy);
    await finishSignIn(base, "id", " 123 4-56 ", spy);
    expect(seen[0].url).not.toContain("example.com");
    expect(JSON.parse(seen[1].body).code).toBe("123456");
  });

  it("maps errors and fails closed", async () => {
    expect(await finishSignIn(base, "id", "1", answer(401, invalidCode))).toEqual({ ok: false, error: "invalid_code" });
    expect(await startSignIn(base, "a", answer(503, { code: "sign_in_unavailable" }))).toEqual({ ok: false, error: "unavailable" });
    for (const request of [down, answer(201, {}), answer(500, invalidCode.message)]) {
      expect(await finishSignIn(base, "id", "1", request)).toEqual({ ok: false, error: "connection" });
    }
  });

  it("does not confuse an outage with being signed out", async () => {
    expect(await loadSession(base, "token", answer(401, {}))).toEqual({ kind: "signed_out" });
    expect(await loadSession(base, undefined, down)).toEqual({ kind: "signed_out" });
    for (const request of [down, answer(500, {}), answer(200, {})]) {
      expect(await loadSession(base, "token", request)).toEqual({ kind: "unknown" });
    }
  });

  it("shows only known errors from the URL", () => {
    expect(knownError("invalid_code")).toBe("invalid_code");
    for (const value of ["Ligue para 0800", ["invalid_code"], undefined]) expect(knownError(value)).toBeUndefined();
  });

  it("uses secure, script-proof cookies unless local development opts out", () => {
    const { session: name, options } = cookieSettings({});
    expect(name).toBe("__Host-session");
    expect(options).toEqual({ httpOnly: true, secure: true, sameSite: "lax", path: "/" });
    expect(cookieSettings({ WEB_INSECURE_LOCAL_COOKIE: "1" }).options).toMatchObject({ secure: false, httpOnly: true });
  });

  it("rejects a tampered challenge cookie", () => {
    expect(parseChallenge(`${challenge.challenge_id}.10`)).toEqual({ id: challenge.challenge_id, minutes: 10 });
    for (const value of ["", "x.10", `${challenge.challenge_id}.abc`]) expect(parseChallenge(value)).toBeUndefined();
  });
});
