import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { Api, type ApiFailure } from "./agreements";
import { apiBaseUrl } from "./config";
import { cookieSettings } from "./cookies";

/** An API client for the signed-in person, or a redirect to sign in. */
export async function signedInApi(): Promise<Api> {
  const token = (await cookies()).get(cookieSettings().session)?.value;
  if (!token) redirect("/entrar");
  return new Api(apiBaseUrl(), token);
}

/** The API client for whoever is here, signed in or not. */
export async function anyApi(): Promise<Api> {
  return new Api(apiBaseUrl(), (await cookies()).get(cookieSettings().session)?.value);
}

/** Error codes the pages know how to explain. Anything else is generic. */
export const knownErrors = [
  "not_found",
  "conflict",
  "closed",
  "no_change",
  "invitation_refused",
  "invitation_closed",
  "invitee_email_required",
  "invalid_email",
  "adult_required",
  "method_required",
  "invalid_terms",
  "too_many_requests",
  "unavailable",
  "generic",
] as const;
export type KnownError = (typeof knownErrors)[number];

export function errorOf(failure: ApiFailure): KnownError {
  if (failure.status === 401) redirect("/entrar");
  switch (failure.code) {
    case "not_draft":
    case "not_open":
    case "stale_draft":
    case "content_unavailable":
    case "not_allowed":
      return "conflict";
    case "sign_in_unavailable":
      return "unavailable";
  }
  return knownErrors.find((k) => k === failure.code) ?? "generic";
}

export function knownPageError(value: unknown): KnownError | undefined {
  return knownErrors.find((k) => k === value);
}

const problems = ["required", "too_long", "invalid_characters", "invalid"] as const;
const fields = ["creator_name", "invitee_name", "what", "done_when", "due", "due_date", "amount_cents", "currency"];

/** "what:required,due:required" from the URL, keeping only names and codes we know. */
export function fieldProblems(value: unknown): { field: string; key: `terms.error.${(typeof problems)[number]}` }[] {
  if (typeof value !== "string") return [];
  return value.split(",").flatMap((pair) => {
    const [field, problem] = pair.split(":");
    const known = problems.find((p) => p === problem);
    return fields.includes(field) && known ? [{ field, key: `terms.error.${known}` as const }] : [];
  });
}
