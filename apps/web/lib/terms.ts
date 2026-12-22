import type { Agreement, AgreementSummary, Event, Role, Terms, Version } from "@agreements/api-client";
import type { StringKey } from "./strings";

export const emptyTerms: Terms = {
  creator_name: "",
  invitee_name: "",
  what: "",
  done_when: "",
  due: "",
  due_date: "",
  amount_cents: 0,
  currency: "",
};

/**
 * Reads a Brazilian amount such as "1.500,50", "150" or "R$ 99,9" into centavos.
 * An empty value is no amount; anything unreadable is undefined.
 */
export function parseAmount(raw: string): number | undefined {
  const text = raw.replace(/R\$|\s/g, "");
  if (text === "") return 0;
  const match = /^(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d{1,2}))?$/.exec(text);
  if (!match) return undefined;
  const cents = Number(match[1].replace(/\./g, "")) * 100 + Number((match[2] ?? "0").padEnd(2, "0"));
  return Number.isSafeInteger(cents) && cents <= 100_000_000_000 ? cents : undefined;
}

export function formatAmount(cents: number): string {
  return new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" }).format(cents / 100);
}

/** For the amount field: "1500,50", without a currency sign. */
export function amountInput(cents: number): string {
  if (cents === 0) return "";
  return new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 2, useGrouping: false }).format(cents / 100);
}

/** A calendar date, never shifted by a time zone. */
export function formatDate(ymd: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(ymd);
  return match ? `${match[3]}/${match[2]}/${match[1]}` : ymd;
}

export function formatMoment(iso: string): string {
  return new Intl.DateTimeFormat("pt-BR", { dateStyle: "short", timeStyle: "short", timeZone: "America/Sao_Paulo" }).format(new Date(iso));
}

export function formatDateTime(iso: string): string {
  return new Intl.DateTimeFormat("pt-BR", { dateStyle: "short", timeZone: "America/Sao_Paulo" }).format(new Date(iso));
}

/** The form speaks of "you" and "the other person"; the terms speak of creator and invitee. */
export function termsFromForm(form: FormData, role: Role): Terms | undefined {
  const field = (name: string) => {
    const value = form.get(name);
    return typeof value === "string" ? value : "";
  };
  const amount = parseAmount(field("amount"));
  if (amount === undefined) return undefined;
  const due = field("due");
  const mine = field("your_name");
  const theirs = field("other_name");
  return {
    creator_name: role === "creator" ? mine : theirs,
    invitee_name: role === "creator" ? theirs : mine,
    what: field("what"),
    done_when: field("done_when"),
    due: due === "date" || due === "no_date" ? due : "",
    due_date: due === "date" ? field("due_date") : "",
    amount_cents: amount,
    currency: amount > 0 ? "BRL" : "",
  };
}

export function myName(terms: Terms, role: Role): string {
  return role === "creator" ? terms.creator_name : terms.invitee_name;
}

export function otherName(terms: Terms, role: Role): string {
  return role === "creator" ? terms.invitee_name : terms.creator_name;
}

export type DisplayStatus = "draft" | "awaiting_you" | "awaiting_other" | "active" | "changed" | "declined" | "withdrawn" | "expired";

export function displayStatus(a: Pick<AgreementSummary, "state" | "change_pending" | "needs_response">): DisplayStatus {
  if (a.state === "active") return a.change_pending ? "changed" : "active";
  if (a.state === "awaiting_acceptance") return a.needs_response ? "awaiting_you" : "awaiting_other";
  return a.state;
}

export function needsResponse(a: Agreement): boolean {
  return a.versions.some((v) => v.state === "sent" && !v.accepted_by.includes(a.role));
}

export const versionIn = (a: Agreement, state: Version["state"]) => a.versions.find((v) => v.state === state);
export const myDraft = (a: Agreement) => a.versions.find((v) => v.state === "draft" && v.author === a.role);
export const offer = (a: Agreement) => versionIn(a, "sent");
export const active = (a: Agreement) => versionIn(a, "active");

/** The terms both people last saw together: the active version, else the latest sent one. */
export function shownVersion(a: Agreement): Version | undefined {
  return offer(a) ?? active(a) ?? [...a.versions].filter((v) => v.number > 0).sort((x, y) => y.number - x.number)[0];
}

export type Change = { field: keyof Terms; before: string; after: string };

/** What a proposal changes, field by field, in words a person reads. */
export function changes(before: Terms, after: Terms): Change[] {
  const words = (t: Terms): Record<keyof Terms, string> => ({
    creator_name: t.creator_name,
    invitee_name: t.invitee_name,
    what: t.what,
    done_when: t.done_when,
    due: t.due === "date" ? formatDate(t.due_date) : t.due === "no_date" ? "—" : "",
    due_date: "",
    amount_cents: t.amount_cents ? formatAmount(t.amount_cents) : "—",
    currency: "",
  });
  const b = words(before);
  const a = words(after);
  return (Object.keys(b) as (keyof Terms)[]).filter((k) => b[k] !== a[k]).map((k) => ({ field: k, before: b[k], after: a[k] }));
}

export const fieldLabel: Record<keyof Terms, StringKey> = {
  creator_name: "terms.your_name",
  invitee_name: "terms.other_name",
  what: "terms.what",
  done_when: "terms.done_when",
  due: "terms.due",
  due_date: "terms.due_date_label",
  amount_cents: "terms.amount",
  currency: "terms.amount",
};

export function eventKey(e: Event): StringKey {
  switch (e.type) {
    case "agreement_created":
    case "draft_started":
    case "draft_discarded":
    case "version_sent":
    case "version_accepted":
    case "version_activated":
    case "version_declined":
    case "version_withdrawn":
    case "version_expired":
    case "version_superseded":
    case "version_replaced":
      return `event.${e.type}`;
    default:
      return "event.other";
  }
}
