import Link from "next/link";
import { cookies } from "next/headers";
import { connection } from "next/server";
import { redirect } from "next/navigation";
import { cookieSettings, isInvitationToken } from "../../lib/cookies";
import { anyApi, knownPageError } from "../../lib/session";
import { t } from "../../lib/strings";
import { notMe, sendInvitationCode } from "../acordos/actions";
import { Problem } from "../acordos/parts";
import { SubmitButton } from "../submit-button";

// The notice comes first (D2). It shows nothing from the terms, not even names.
export default async function InvitationNotice({ searchParams }: { searchParams: Promise<Record<string, unknown>> }) {
  await connection();
  const error = knownPageError((await searchParams).erro);
  const token = (await cookies()).get(cookieSettings().invitation)?.value;
  if (!isInvitationToken(token)) {
    return (
      <main>
        <h1>{t("invitation.title")}</h1>
        <p>{t("invitation.missing")}</p>
      </main>
    );
  }
  const notice = await (await anyApi()).invitation(token);
  if (notice.ok && notice.value.agreement_id) redirect("/convite/abrir");
  const open = notice.ok && notice.value.state === "open";
  return (
    <main>
      <h1>{t("invitation.title")}</h1>
      <Problem error={error && `error.${error}`} />
      {!notice.ok && <p role="alert">{t(notice.code === "not_found" ? "invitation.closed" : "error.generic")}</p>}
      {notice.ok && !open && <p>{t("invitation.closed")}</p>}
      {open && (
        <>
          <p>{t("invitation.body", { hint: notice.value.email_hint })}</p>
          <p>{t("invitation.free")}</p>
          <form action={sendInvitationCode}>
            <SubmitButton label={t("invitation.send_code")} busyLabel={t("common.loading")} />
          </form>
          <p>{t("auth.adults")}</p>
        </>
      )}
      <section aria-labelledby="safety-title">
        <h2 id="safety-title">{t("safety.title")}</h2>
        <form action={notMe}>
          <SubmitButton label={t("invitation.not_me")} busyLabel={t("common.loading")} secondary />
        </form>
        <Link className="button" href="/convite/denunciar">
          {t("report.title")}
        </Link>
      </section>
    </main>
  );
}
