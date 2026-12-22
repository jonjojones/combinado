import Link from "next/link";
import { connection } from "next/server";
import { redirect } from "next/navigation";
import { errorOf, fieldProblems, knownPageError, signedInApi } from "../../../../lib/session";
import { t } from "../../../../lib/strings";
import { myDraft } from "../../../../lib/terms";
import { saveDraft } from "../../actions";
import { Problem, TermsForm } from "../../parts";

export default async function EditDraft({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>;
  searchParams: Promise<Record<string, unknown>>;
}) {
  await connection();
  const { id } = await params;
  const query = await searchParams;
  const result = await (await signedInApi()).get(id);
  if (!result.ok) redirect(`/?erro=${errorOf(result)}`);
  const a = result.value;
  const draft = myDraft(a);
  if (!draft?.terms) redirect(`/acordos/${encodeURIComponent(id)}`);
  const error = query.erro === "amount" ? "terms.error.amount" : knownPageError(query.erro);
  const isChange = draft.base_id !== undefined;
  return (
    <main>
      <Link href={`/acordos/${encodeURIComponent(id)}`}>{t("common.back")}</Link>
      <h1>{t(isChange ? "terms.change_title" : "terms.edit_title")}</h1>
      {isChange && <p>{t("change.explain")}</p>}
      <Problem error={error === "terms.error.amount" ? error : error && `error.${error}`} />
      <TermsForm
        terms={draft.terms}
        role={a.role}
        action={saveDraft.bind(null, a.id, draft.id, a.role)}
        problems={fieldProblems(query.campos)}
      />
    </main>
  );
}
