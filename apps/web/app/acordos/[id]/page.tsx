import Link from "next/link";
import type { Agreement, Version } from "@agreements/api-client";
import { connection } from "next/server";
import { redirect } from "next/navigation";
import { errorOf, knownPageError, signedInApi } from "../../../lib/session";
import { t } from "../../../lib/strings";
import {
  active,
  displayStatus,
  eventKey,
  formatDateTime,
  formatMoment,
  myDraft,
  needsResponse,
  offer,
  otherName,
  shownVersion,
} from "../../../lib/terms";
import { SubmitButton } from "../../submit-button";
import { accept, decline, renewLink, setBlock, startChange, withdraw } from "../actions";
import { Affirmations, Changes, Problem, Status, Summary } from "../parts";

export default async function AgreementPage({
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
  const here = `/acordos/${encodeURIComponent(a.id)}`;
  const draft = myDraft(a);
  const open = offer(a);
  const current = active(a);
  const shown = shownVersion(a);
  const named = shown?.terms ?? draft?.terms;
  const other = (named && otherName(named, a.role)) || "—";
  const status = displayStatus({ state: a.state, change_pending: a.change_pending, needs_response: needsResponse(a) });
  const closed = a.state === "declined" || a.state === "withdrawn" || a.state === "expired";
  const who = (role: string) => (role === a.role ? t("detail.you") : other);

  return (
    <main>
      <Link href="/">{t("common.back")}</Link>
      <h1>{(named?.what.split("\n")[0] || t("list.untitled")).slice(0, 80)}</h1>
      <Status status={status} />
      <Problem error={error && `error.${error}`} />

      {a.state === "draft" && draft?.terms && (
        <section aria-labelledby="draft-title">
          <h2 id="draft-title">{t("detail.draft")}</h2>
          <Summary terms={draft.terms} />
          <p className="hint">{t("terms.private")}</p>
          <div className="actions">
            <Link className="button primary" href={`${here}/enviar`}>
              {t("terms.review")}
            </Link>
            <Link className="button" href={`${here}/editar`}>
              {t("terms.edit_title")}
            </Link>
          </div>
        </section>
      )}

      {open?.terms && (
        <section aria-labelledby="offer-title" id="responder">
          <h2 id="offer-title">
            {t("detail.offer")} · {t("detail.version", { number: String(open.number) })}
          </h2>
          {current?.terms && open.base_id === current.id ? (
            <>
              <h3>{t("change.title")}</h3>
              <Changes before={current.terms} after={open.terms} role={a.role} />
              <p>{t("change.explain")}</p>
            </>
          ) : (
            <Summary terms={open.terms} />
          )}
          <Accepted version={open} who={who} />
          {needsResponse(a) ? (
            <Respond a={a} version={open} />
          ) : (
            <>
              {open.expires_at && <p>{t("detail.waiting", { name: other, date: formatDateTime(open.expires_at) })}</p>}
              {open.author === a.role && (
                <div className="actions">
                  {a.role === "creator" && !a.invitee_joined && (
                    <form action={renewLink.bind(null, a.id)}>
                      <p className="hint">{t("invite.renew_body")}</p>
                      <SubmitButton label={t("invite.renew")} busyLabel={t("common.loading")} secondary />
                    </form>
                  )}
                  <form action={withdraw.bind(null, a.id, open.id)}>
                    <SubmitButton label={t("withdraw.submit")} busyLabel={t("common.loading")} secondary />
                  </form>
                </div>
              )}
            </>
          )}
        </section>
      )}

      {current?.terms && (
        <section aria-labelledby="current-title">
          <h2 id="current-title">
            {t("detail.current")} · {t("detail.version", { number: String(current.number) })}
          </h2>
          <Summary terms={current.terms} />
          <Accepted version={current} who={who} />
        </section>
      )}

      {!closed && a.state !== "draft" && (
        <section aria-labelledby="change-title">
          <h2 id="change-title">{t("change.start")}</h2>
          <p>{t("change.explain")}</p>
          {draft ? (
            <Link className="button" href={`${here}/editar`}>
              {t("change.continue")}
            </Link>
          ) : (
            <form action={startChange.bind(null, a.id)}>
              <SubmitButton label={t("change.start")} busyLabel={t("common.loading")} secondary />
            </form>
          )}
        </section>
      )}

      {closed && (
        <section>
          <p>{t("detail.closed")}</p>
          {shown?.terms ? <Summary terms={shown.terms} /> : <p>{t("detail.unavailable")}</p>}
        </section>
      )}

      {a.events.length > 0 && (
        <section aria-labelledby="history-title">
          <h2 id="history-title">{t("detail.history")}</h2>
          <ul className="history">
            {[...a.events].reverse().map((e) => {
              const v = a.versions.find((x) => x.id === e.version_id);
              return (
                <li key={e.seq}>
                  <time dateTime={e.at}>{formatMoment(e.at)}</time>{" "}
                  {t(eventKey(e), { actor: e.actor ? capital(who(e.actor)) : "", number: String(v?.number ?? "") })}
                </li>
              );
            })}
          </ul>
        </section>
      )}

      <section aria-labelledby="safety-title" id="seguranca">
        <h2 id="safety-title">{t("safety.title")}</h2>
        {a.role === "invitee" &&
          (a.blocked ? (
            <form action={setBlock.bind(null, a.id, false)}>
              <p role="status">{t("block.done")}</p>
              <SubmitButton label={t("unblock.submit")} busyLabel={t("common.loading")} secondary />
            </form>
          ) : (
            <form action={setBlock.bind(null, a.id, true)}>
              <p>{t("block.body")}</p>
              <SubmitButton label={t("block.submit")} busyLabel={t("common.loading")} secondary />
            </form>
          ))}
        <Link className="button" href={`${here}/denunciar`}>
          {t("report.title")}
        </Link>
      </section>
    </main>
  );
}

const capital = (s: string) => s.charAt(0).toLocaleUpperCase("pt-BR") + s.slice(1);

function Accepted({ version, who }: { version: Version; who: (role: string) => string }) {
  if (version.accepted_by.length === 0) return null;
  return <p className="hint">{t("detail.accepted", { names: version.accepted_by.map(who).join(", ") })}</p>;
}

function Respond({ a, version }: { a: Agreement; version: Version }) {
  return (
    <>
      <form action={accept.bind(null, a.id, version.id)}>
        <h3>{t("accept.title")}</h3>
        <p>{t("review.binding")}</p>
        <Affirmations />
        <SubmitButton label={t("accept.submit")} busyLabel={t("common.loading")} />
      </form>
      <form action={decline.bind(null, a.id, version.id)}>
        <p className="hint">{t("decline.body")}</p>
        <SubmitButton label={t("decline.submit")} busyLabel={t("common.loading")} secondary />
      </form>
    </>
  );
}
