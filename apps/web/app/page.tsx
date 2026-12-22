import Link from "next/link";
import { cookies } from "next/headers";
import { connection } from "next/server";
import { Api } from "../lib/agreements";
import { loadSession } from "../lib/auth";
import { apiBaseUrl, displayName } from "../lib/config";
import { cookieSettings } from "../lib/cookies";
import { loadHealth } from "../lib/health";
import { knownPageError } from "../lib/session";
import { t } from "../lib/strings";
import { displayStatus, formatDateTime } from "../lib/terms";
import { Account } from "./account";
import { Problem, Status } from "./acordos/parts";

export default async function Home({ searchParams }: { searchParams: Promise<Record<string, unknown>> }) {
  await connection();
  const error = knownPageError((await searchParams).erro);
  const token = (await cookies()).get(cookieSettings().session)?.value;
  const [health, session] = await Promise.all([loadHealth(apiBaseUrl()), loadSession(apiBaseUrl(), token)]);
  const list = session.kind === "signed_in" ? await new Api(apiBaseUrl(), token).list() : undefined;

  return (
    <main>
      <h1>{displayName()}</h1>
      <p>{t("tagline")}</p>
      <Problem error={error && `error.${error}`} />
      {session.kind === "signed_out" && <p>{t("home.signed_out")}</p>}
      {session.kind === "signed_in" && (
        <section aria-labelledby="list-title">
          <h2 id="list-title">{t("home.title")}</h2>
          <Link className="button primary" href="/acordos/novo">
            {t("home.new")}
          </Link>
          {list && !list.ok && (
            <p role="alert">
              {t("error.generic")}{" "}
              {/* eslint-disable-next-line @next/next/no-html-link-for-pages */}
              <a href="/">{t("home.retry")}</a>
            </p>
          )}
          {list?.ok && list.value.items.length === 0 && <p>{t("home.empty")}</p>}
          {list?.ok && list.value.items.length > 0 && (
            <ul className="agreements">
              {list.value.items.map((item) => (
                <li key={item.id}>
                  <Link href={`/acordos/${encodeURIComponent(item.id)}`}>
                    <strong>{item.title || t("list.untitled")}</strong>
                    {item.other_name && <span>{t("list.with", { name: item.other_name })}</span>}
                    <Status status={displayStatus(item)} />
                    <span className="hint">{t("list.updated", { date: formatDateTime(item.updated_at) })}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
      <Account state={session} />
      {health.kind !== "ok" && (
        <section aria-labelledby="health-title">
          <h2 id="health-title">{t("health.title")}</h2>
          <p role="status">{t(`health.${health.kind}`)}</p>
          {health.kind !== "unreachable" && <p>{t("health.version", { version: health.version })}</p>}
          {/* A full navigation, so a service worker or router cache cannot replay the old state. */}
          {/* eslint-disable-next-line @next/next/no-html-link-for-pages */}
          <a className="button" href="/">
            {t("health.retry")}
          </a>
        </section>
      )}
    </main>
  );
}
