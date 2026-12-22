import Link from "next/link";
import { connection } from "next/server";
import { signedInApi, knownPageError } from "../../../lib/session";
import { t } from "../../../lib/strings";
import { emptyTerms } from "../../../lib/terms";
import { createDraft } from "../actions";
import { Problem, TermsForm } from "../parts";

export default async function NewAgreement({ searchParams }: { searchParams: Promise<Record<string, unknown>> }) {
  await connection();
  await signedInApi();
  const query = await searchParams;
  const error = query.erro === "amount" ? "terms.error.amount" : knownPageError(query.erro);
  return (
    <main>
      <Link href="/">{t("common.back")}</Link>
      <h1>{t("terms.new_title")}</h1>
      <Problem error={error === "terms.error.amount" ? error : error && `error.${error}`} />
      <TermsForm terms={emptyTerms} role="creator" action={createDraft} />
    </main>
  );
}
