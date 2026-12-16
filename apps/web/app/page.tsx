import { connection } from "next/server";
import { apiBaseUrl, displayName } from "../lib/config";
import { loadHealth } from "../lib/health";
import { t } from "../lib/strings";

export default async function Home() {
  await connection();
  const health = await loadHealth(apiBaseUrl());

  return (
    <main>
      <h1>{displayName()}</h1>
      <p>{t("tagline")}</p>
      <section aria-labelledby="health-title">
        <h2 id="health-title">{t("health.title")}</h2>
        <p role="status">{t(`health.${health.kind}`)}</p>
        {health.kind !== "unreachable" && <p>{t("health.version", { version: health.version })}</p>}
        {health.kind !== "ok" && (
          // A full navigation, so a service worker or router cache cannot replay the old state.
          // eslint-disable-next-line @next/next/no-html-link-for-pages
          <a className="button" href="/">{t("health.retry")}</a>
        )}
      </section>
    </main>
  );
}
