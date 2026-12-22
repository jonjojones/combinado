import Link from "next/link";
import { connection } from "next/server";
import { knownPageError, signedInApi } from "../../../../lib/session";
import { t } from "../../../../lib/strings";
import { report } from "../../actions";
import { Problem, ReportForm } from "../../parts";

export default async function Report({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>;
  searchParams: Promise<Record<string, unknown>>;
}) {
  await connection();
  await signedInApi();
  const { id } = await params;
  const query = await searchParams;
  const error = knownPageError(query.erro);
  return (
    <main>
      <Link href={`/acordos/${encodeURIComponent(id)}`}>{t("common.back")}</Link>
      <h1>{t("report.title")}</h1>
      <Problem error={error && `error.${error}`} />
      {query.ok === "1" ? <p role="status">{t("report.done")}</p> : <ReportForm action={report.bind(null, id)} />}
    </main>
  );
}
