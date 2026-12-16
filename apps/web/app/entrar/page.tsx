import { connection } from "next/server";
import { knownError } from "../../lib/auth";
import { t } from "../../lib/strings";
import { sendCode } from "../auth-actions";
import { SubmitButton } from "../submit-button";

export default async function EnterEmail({ searchParams }: { searchParams: Promise<Record<string, unknown>> }) {
  await connection();
  const error = knownError((await searchParams).erro);

  return (
    <main>
      <h1>{t("auth.email.title")}</h1>
      <p>{t("auth.email.body")}</p>
      {error && <p className="error" id="error" role="alert">{t(`auth.error.${error}`)}</p>}
      <form action={sendCode}>
        <label htmlFor="email">{t("auth.email.label")}</label>
        <input
          id="email"
          name="email"
          type="email"
          autoComplete="email"
          autoCapitalize="none"
          spellCheck={false}
          maxLength={254}
          required
          aria-describedby={error && "error"}
        />
        <SubmitButton label={t("auth.email.submit")} busyLabel={t("auth.loading")} />
      </form>
      <p>{t("auth.safety")}</p>
      <p>{t("auth.adults")}</p>
      {/* A full navigation, so the router cache cannot replay an old sign-in state. */}
      {/* eslint-disable-next-line @next/next/no-html-link-for-pages */}
      <a className="button" href="/">{t("auth.cancel")}</a>
    </main>
  );
}
