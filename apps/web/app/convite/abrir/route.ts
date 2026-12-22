import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { Api } from "../../../lib/agreements";
import { apiBaseUrl, webBaseUrl } from "../../../lib/config";
import { cookieSettings, isInvitationToken } from "../../../lib/cookies";

// After the code: open the agreement if this person proved the invited email, and forget the link.
export async function GET() {
  const jar = await cookies();
  const { invitation, session, options } = cookieSettings();
  const token = jar.get(invitation)?.value;
  // The configured public origin, so the cookie and the next page are on the same host.
  const go = (path: string) => NextResponse.redirect(new URL(path, webBaseUrl()), 303);
  if (!isInvitationToken(token)) return go("/");
  const notice = await new Api(apiBaseUrl(), jar.get(session)?.value).invitation(token);
  const id = notice.ok ? notice.value.agreement_id : undefined;
  if (!id) return go("/convite");
  const response = go(`/acordos/${encodeURIComponent(id)}`);
  response.cookies.set(invitation, "", { ...options, maxAge: 0 });
  return response;
}
