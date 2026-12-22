import Link from "next/link";
import { cookies } from "next/headers";
import { connection } from "next/server";
import { redirect } from "next/navigation";
import { cookieSettings, parseShareLink } from "../../../../lib/cookies";
import { webBaseUrl } from "../../../../lib/config";
import { errorOf, signedInApi } from "../../../../lib/session";
import { t } from "../../../../lib/strings";
import { formatDateTime, offer, otherName } from "../../../../lib/terms";
import { Share } from "./share";

export default async function ShareLink({ params }: { params: Promise<{ id: string }> }) {
  await connection();
  const { id } = await params;
  const link = parseShareLink((await cookies()).get(cookieSettings().shareLink)?.value);
  const back = `/acordos/${encodeURIComponent(id)}`;
  if (!link || link.id !== id) redirect(back);
  const result = await (await signedInApi()).get(id);
  if (!result.ok) redirect(`/?erro=${errorOf(result)}`);
  const open = offer(result.value);
  if (!open?.terms || !open.expires_at) redirect(back);
  const url = new URL(`/c/${link.token}`, webBaseUrl()).toString();
  return (
    <main>
      <h1>{t("invite.title")}</h1>
      <p>{t("invite.body", { name: otherName(open.terms, result.value.role) || "—", date: formatDateTime(open.expires_at) })}</p>
      <Share url={url} shareLabel={t("invite.share")} copyLabel={t("invite.copy")} copiedLabel={t("invite.copied")} />
      <Link className="button" href={back}>
        {t("invite.done")}
      </Link>
    </main>
  );
}
