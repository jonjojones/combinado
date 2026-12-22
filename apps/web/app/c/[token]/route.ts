import { NextResponse } from "next/server";
import { webBaseUrl } from "../../../lib/config";
import { cookieSettings, isInvitationToken } from "../../../lib/cookies";

// The share link. Its token moves into an httpOnly cookie at once, so it leaves the address bar
// and history, and no later page carries it in a URL or a Referer. Opening a link changes nothing.
export async function GET(_: Request, { params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  // The configured public origin, so the cookie and the next page are on the same host.
  const response = NextResponse.redirect(new URL("/convite", webBaseUrl()), 303);
  response.headers.set("Cache-Control", "no-store");
  if (isInvitationToken(token)) {
    const { invitation, options } = cookieSettings();
    response.cookies.set(invitation, token, { ...options, maxAge: 24 * 60 * 60 });
  }
  return response;
}
