"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { finishSignIn, revokeSession, startSignIn } from "../lib/auth";
import { apiBaseUrl } from "../lib/config";
import { cookieSettings, isInvitationToken, parseChallenge } from "../lib/cookies";

// Next.js rejects a server action posted from another origin.

function field(form: FormData, name: string): string {
  const value = form.get(name);
  return typeof value === "string" ? value : "";
}

export async function sendCode(form: FormData) {
  const result = await startSignIn(apiBaseUrl(), field(form, "email"));
  if (!result.ok) redirect(`/entrar?erro=${result.error}`);

  const { challenge, options } = cookieSettings();
  const { challenge_id, expires_in_seconds } = result.value;
  (await cookies()).set(challenge, `${challenge_id}.${Math.round(expires_in_seconds / 60)}`, {
    ...options,
    maxAge: expires_in_seconds,
  });
  redirect("/entrar/codigo");
}

export async function enterCode(form: FormData) {
  const jar = await cookies();
  const { challenge, session, options } = cookieSettings();
  const pending = parseChallenge(jar.get(challenge)?.value);
  if (!pending) redirect("/entrar?erro=invalid_code");

  const result = await finishSignIn(apiBaseUrl(), pending.id, field(form, "code"));
  if (!result.ok) redirect(`/entrar/codigo?erro=${result.error}`);

  jar.set(session, result.value.token, { ...options, expires: new Date(result.value.session.expires_at) });
  // Set to expire rather than deleted, because deleting a __Host- cookie needs the same options.
  jar.set(challenge, "", { ...options, maxAge: 0 });
  // Someone who came through an invitation goes on to the agreement.
  redirect(isInvitationToken(jar.get(cookieSettings().invitation)?.value) ? "/convite/abrir" : "/");
}

export async function signOut() {
  const jar = await cookies();
  const { session, options } = cookieSettings();
  const token = jar.get(session)?.value;
  if (token) await revokeSession(apiBaseUrl(), token);
  jar.set(session, "", { ...options, maxAge: 0 });
  redirect("/");
}
