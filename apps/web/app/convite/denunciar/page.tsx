import Link from "next/link";
import { connection } from "next/server";
import { knownPageError } from "../../../lib/session";
import { t } from "../../../lib/strings";
import { reportInvitation } from "../../acordos/actions";
import { Problem, ReportForm } from "../../acordos/parts";

export default async function ReportInvitation({ searchParams }: { searchParams: Promise<Record<string, unknown>> }) {
  await connection();
  const query = await searchParams;
  const error = knownPageError(query.erro);
  return (
    <main>
      <Link href="/convite">{t("common.back")}</Link>
      <h1>{t("report.title")}</h1>
      <Problem error={error && `error.${error}`} />
      {query.ok === "1" ? <p role="status">{t("report.done")}</p> : <ReportForm action={reportInvitation} />}
    </main>
  );
}
