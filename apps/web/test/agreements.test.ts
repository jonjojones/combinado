import type { Agreement, Terms } from "@agreements/api-client";
import { describe, expect, it } from "vitest";
import { Api, isReason } from "../lib/agreements";
import { isInvitationToken, parseShareLink } from "../lib/cookies";
import { fieldProblems } from "../lib/session";
import { changes, displayStatus, formatAmount, formatDate, needsResponse, parseAmount, shownVersion, termsFromForm } from "../lib/terms";

const terms: Terms = {
  creator_name: "Ana",
  invitee_name: "Bruno",
  what: "Cuidar do gato",
  done_when: "Ana volta",
  due: "date",
  due_date: "2027-01-09",
  amount_cents: 15000,
  currency: "BRL",
};

describe("amounts", () => {
  it("reads Brazilian amounts into centavos", () => {
    expect(parseAmount("")).toBe(0);
    expect(parseAmount("150")).toBe(15000);
    expect(parseAmount("150,5")).toBe(15050);
    expect(parseAmount("R$ 1.500,50")).toBe(150050);
    expect(parseAmount("1.000.000")).toBe(100000000);
  });

  it("refuses what it cannot read rather than guessing", () => {
    for (const raw of ["abc", "1,234", "1.50", "-5", "1.5000,00", "999999999999"]) expect(parseAmount(raw)).toBeUndefined();
  });

  it("shows dates without shifting them", () => {
    expect(formatDate("2027-01-09")).toBe("09/01/2027");
  });
});

describe("forms", () => {
  const form = (values: Record<string, string>) => {
    const f = new FormData();
    for (const [k, v] of Object.entries(values)) f.set(k, v);
    return f;
  };

  it("maps you and the other person to the right side", () => {
    const values = { your_name: "Bruno", other_name: "Ana", what: "x", done_when: "", due: "no_date", due_date: "2027-01-01", amount: "" };
    expect(termsFromForm(form(values), "invitee")).toMatchObject({ creator_name: "Ana", invitee_name: "Bruno", due: "no_date", due_date: "", amount_cents: 0, currency: "" });
    expect(termsFromForm(form({ ...values, amount: "10" }), "creator")).toMatchObject({ creator_name: "Bruno", amount_cents: 1000, currency: "BRL" });
    expect(termsFromForm(form({ ...values, amount: "dez" }), "creator")).toBeUndefined();
    expect(termsFromForm(form({ ...values, due: "sempre" }), "creator")?.due).toBe("");
  });

  it("keeps only known problems from the URL", () => {
    expect(fieldProblems("what:required,due:required,cpf:required,what:<script>")).toEqual([
      { field: "what", key: "terms.error.required" },
      { field: "due", key: "terms.error.required" },
    ]);
    expect(fieldProblems(["what:required"])).toEqual([]);
  });
});

describe("changes and status", () => {
  it("lists every changed field and nothing else", () => {
    const after = { ...terms, due_date: "2027-01-10", amount_cents: 0, currency: "" };
    expect(changes(terms, after)).toEqual([
      { field: "due", before: "09/01/2027", after: "10/01/2027" },
      { field: "amount_cents", before: formatAmount(15000), after: "—" },
    ]);
    expect(changes(terms, terms)).toEqual([]);
  });

  it("names the state from this person's side", () => {
    expect(displayStatus({ state: "awaiting_acceptance", change_pending: false, needs_response: true })).toBe("awaiting_you");
    expect(displayStatus({ state: "awaiting_acceptance", change_pending: false, needs_response: false })).toBe("awaiting_other");
    expect(displayStatus({ state: "active", change_pending: true, needs_response: false })).toBe("changed");
    expect(displayStatus({ state: "expired", change_pending: false, needs_response: false })).toBe("expired");
  });

  it("knows when this person must answer", () => {
    const a: Agreement = {
      id: "a",
      role: "invitee",
      state: "awaiting_acceptance",
      change_pending: false,
      invitee_joined: true,
      blocked: false,
      events: [],
      versions: [{ id: "v", number: 1, author: "creator", state: "sent", content_available: true, terms, accepted_by: ["creator"] }],
    };
    expect(needsResponse(a)).toBe(true);
    expect(shownVersion(a)?.id).toBe("v");
    expect(needsResponse({ ...a, role: "creator" })).toBe(false);
  });
});

describe("api", () => {
  const answer = (status: number, body: unknown) =>
    (async () => new Response(status === 204 ? null : JSON.stringify(body), { status })) as typeof fetch;

  it("passes on error codes and field problems, never the message", async () => {
    const api = new Api("http://api.test", "t", answer(400, { code: "invalid_terms", message: "x", request_id: "r", fields: [{ field: "what", problem: "required" }] }));
    expect(await api.edit("a", "v", terms)).toEqual({ ok: false, status: 400, code: "invalid_terms", fields: [{ field: "what", problem: "required" }] });
  });

  it("fails closed on answers it does not recognize", async () => {
    expect(await new Api("http://api.test", "t", answer(200, { id: 1 })).get("a")).toEqual({ ok: false, status: 0, code: "connection" });
    const down = (async () => {
      throw new Error("offline");
    }) as typeof fetch;
    expect(await new Api("http://api.test", "t", down).list()).toEqual({ ok: false, status: 0, code: "connection" });
    expect(await new Api("http://api.test", "t", answer(204, null)).block("a", true)).toEqual({ ok: true, value: undefined });
  });

  it("encodes path values and sends the token only as a header", async () => {
    const seen: { url: string; auth: string | null }[] = [];
    const spy = (async (url: URL, init?: RequestInit) => {
      seen.push({ url: String(url), auth: new Headers(init?.headers).get("Authorization") });
      return new Response("{}", { status: 500 });
    }) as typeof fetch;
    await new Api("http://api.test", "secret", spy).get("../session");
    expect(seen[0].url).toBe("http://api.test/v1/agreements/..%2Fsession");
    expect(seen[0].auth).toBe("Bearer secret");
  });

  it("accepts only known report reasons", () => {
    expect(isReason("scam")).toBe(true);
    expect(isReason("devedor")).toBe(false);
  });
});

describe("invitation cookies", () => {
  const token = "A".repeat(43);
  it("accept only well-formed values", () => {
    expect(isInvitationToken(token)).toBe(true);
    expect(isInvitationToken(`${token}x`)).toBe(false);
    const id = "123e4567-e89b-42d3-a456-426614174000";
    expect(parseShareLink(`${id}.${token}`)).toEqual({ id, token });
    expect(parseShareLink(`${id}.short`)).toBeUndefined();
  });
});
