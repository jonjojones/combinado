"use server";

import type { Role } from "@agreements/api-client";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { isReason } from "../../lib/agreements";
import { cookieSettings, isInvitationToken } from "../../lib/cookies";
import { anyApi, errorOf, signedInApi } from "../../lib/session";
import { termsFromForm } from "../../lib/terms";

// Next.js rejects a server action posted from another origin. Never log form data here.

const path = (id: string) => `/acordos/${encodeURIComponent(id)}`;
const checked = (form: FormData, name: string) => form.get(name) === "on";

async function keepShareLink(id: string, token: string) {
  const { shareLink, options } = cookieSettings();
  (await cookies()).set(shareLink, `${id}.${token}`, { ...options, maxAge: 10 * 60 });
}

export async function createDraft(form: FormData) {
  const terms = termsFromForm(form, "creator");
  if (!terms) redirect("/acordos/novo?erro=amount");
  const result = await (await signedInApi()).create(terms);
  if (!result.ok) redirect(`/acordos/novo?erro=${errorOf(result)}`);
  const id = result.value.id;
  redirect(form.get("next") === "review" ? `${path(id)}/enviar` : path(id));
}

export async function saveDraft(id: string, version: string, role: Role, form: FormData) {
  const terms = termsFromForm(form, role);
  if (!terms) redirect(`${path(id)}/editar?erro=amount`);
  const result = await (await signedInApi()).edit(id, version, terms);
  if (!result.ok) {
    const fields = result.fields?.map((f) => `${f.field}:${f.problem}`).join(",") ?? "";
    redirect(`${path(id)}/editar?erro=${errorOf(result)}&campos=${encodeURIComponent(fields)}`);
  }
  redirect(form.get("next") === "review" ? `${path(id)}/enviar` : path(id));
}

export async function startChange(id: string) {
  const result = await (await signedInApi()).startDraft(id);
  if (!result.ok) redirect(`${path(id)}?erro=${errorOf(result)}`);
  redirect(`${path(id)}/editar`);
}

export async function send(id: string, version: string, form: FormData) {
  const email = form.get("invitee_email");
  const result = await (await signedInApi()).send(
    id,
    version,
    checked(form, "adult"),
    checked(form, "method"),
    typeof email === "string" && email.trim() !== "" ? email : undefined,
  );
  if (!result.ok) {
    if (result.code === "invalid_terms") {
      const fields = result.fields?.map((f) => `${f.field}:${f.problem}`).join(",") ?? "";
      redirect(`${path(id)}/editar?erro=invalid_terms&campos=${encodeURIComponent(fields)}`);
    }
    redirect(`${path(id)}/enviar?erro=${errorOf(result)}`);
  }
  if (result.value.invitation) {
    await keepShareLink(id, result.value.invitation.token);
    redirect(`${path(id)}/convite`);
  }
  redirect(path(id));
}

export async function accept(id: string, version: string, form: FormData) {
  const result = await (await signedInApi()).accept(id, version, checked(form, "adult"), checked(form, "method"));
  redirect(result.ok ? path(id) : `${path(id)}?erro=${errorOf(result)}#responder`);
}

export async function decline(id: string, version: string) {
  const result = await (await signedInApi()).decline(id, version);
  redirect(result.ok ? path(id) : `${path(id)}?erro=${errorOf(result)}`);
}

export async function withdraw(id: string, version: string) {
  const result = await (await signedInApi()).withdraw(id, version);
  redirect(result.ok ? path(id) : `${path(id)}?erro=${errorOf(result)}`);
}

export async function renewLink(id: string) {
  const result = await (await signedInApi()).renewInvitation(id);
  if (!result.ok) redirect(`${path(id)}?erro=${errorOf(result)}`);
  await keepShareLink(id, result.value.token);
  redirect(`${path(id)}/convite`);
}

export async function setBlock(id: string, on: boolean) {
  const result = await (await signedInApi()).block(id, on);
  redirect(result.ok ? `${path(id)}#seguranca` : `${path(id)}?erro=${errorOf(result)}`);
}

export async function report(id: string, form: FormData) {
  const reason = form.get("reason");
  if (!isReason(reason)) redirect(`${path(id)}/denunciar`);
  const result = await (await signedInApi()).report(id, reason);
  redirect(result.ok ? `${path(id)}/denunciar?ok=1` : `${path(id)}/denunciar?erro=${errorOf(result)}`);
}

// Invitations: the token lives in an httpOnly cookie, never in a form or a URL after the first visit.

async function invitationToken(): Promise<string> {
  const token = (await cookies()).get(cookieSettings().invitation)?.value;
  if (!isInvitationToken(token)) redirect("/convite");
  return token;
}

export async function sendInvitationCode() {
  const token = await invitationToken();
  const result = await (await anyApi()).invitationCode(token);
  if (!result.ok) redirect(`/convite?erro=${errorOf(result)}`);
  const { challenge, options } = cookieSettings();
  const { challenge_id, expires_in_seconds } = result.value;
  (await cookies()).set(challenge, `${challenge_id}.${Math.round(expires_in_seconds / 60)}`, {
    ...options,
    maxAge: expires_in_seconds,
  });
  redirect("/entrar/codigo");
}

export async function reportInvitation(form: FormData) {
  const token = await invitationToken();
  const reason = form.get("reason");
  if (!isReason(reason)) redirect("/convite/denunciar");
  const result = await (await anyApi()).reportInvitation(token, reason);
  redirect(result.ok ? "/convite/denunciar?ok=1" : `/convite/denunciar?erro=${errorOf(result)}`);
}

/** "Not me" changes nothing on the server (D4): this browser just forgets the link. */
export async function notMe() {
  const { invitation, options } = cookieSettings();
  (await cookies()).set(invitation, "", { ...options, maxAge: 0 });
  redirect("/convite/pronto");
}
