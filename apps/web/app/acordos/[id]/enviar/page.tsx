import Link from "next/link";
import { connection } from "next/server";
import { redirect } from "next/navigation";
import { errorOf, knownPageError, signedInApi } from "../../../../lib/session";
import { t } from "../../../../lib/strings";
import { myDraft, otherName } from "../../../../lib/terms";
import { send } from "../../actions";
import { Affirmations, Changes, Problem, Summary } from "../../parts";
import { SubmitButton } from "../../../submit-button";

export default async function Review({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>;
  searchParams: Promise<Record<string, unknown>>;
}) {
  await connection();
  const { id } = await params;
  const error = knownPageError((await searchParams).erro);
  const result = await (await signedInApi()).get(id);
  if (!result.ok) redirect(`/?erro=${errorOf(result)}`);
  const a = result.value;
  const draft = myDraft(a);
  if (!draft?.terms) redirect(`/acordos/${encodeURIComponent(id)}`);
  const base = draft.base_id ? a.versions.find((v) => v.id === draft.base_id) : undefined;
  const needsEmail = a.role === "creator" && !a.invitee_joined;
  const everSent = a.versions.some((v) => v.number > 0);
  const name = otherName(draft.terms, a.role) || "—";
  return (
    <main>
      <Link href={`/acordos/${encodeURIComponent(id)}/editar`}>{t("review.edit")}</Link>
      <h1>{t("review.title")}</h1>
      <Problem error={error && `error.${error}`} />
      <section aria-labelledby="summary-title">
        <h2 id="summary-title">{t("detail.terms")}</h2>
        <Summary terms={draft.terms} />
      </section>
      {base?.terms && (
        <section aria-labelledby="changes-title">
          <h2 id="changes-title">{t("change.title")}</h2>
          <Changes before={base.terms} after={draft.terms} role={a.role} />
        </section>
      )}
      <form action={send.bind(null, a.id, draft.id)}>
        {needsEmail && (
          <>
            <label htmlFor="invitee_email">{t("review.invitee_email", { name })}</label>
            <span className="hint" id="email-hint">
              {t(everSent ? "review.invitee_email_kept" : "review.invitee_email_hint")}
            </span>
            <input
              id="invitee_email"
              name="invitee_email"
              type="email"
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              maxLength={254}
              required={!everSent}
              aria-describedby="email-hint"
            />
          </>
        )}
        <p>{t("review.binding")}</p>
        <Affirmations />
        <SubmitButton label={t("review.send")} busyLabel={t("common.loading")} />
      </form>
    </main>
  );
}
