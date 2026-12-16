import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { knownError } from "../../../lib/auth";
import { cookieSettings, parseChallenge } from "../../../lib/cookies";
import { t } from "../../../lib/strings";
import { enterCode } from "../../auth-actions";
import { SubmitButton } from "../../submit-button";

export default async function EnterCode({ searchParams }: { searchParams: Promise<Record<string, unknown>> }) {
  const pending = parseChallenge((await cookies()).get(cookieSettings().challenge)?.value);
  if (!pending) redirect("/entrar");
  const error = knownError((await searchParams).erro);

  return (
    <main>
      <h1>{t("auth.code.title")}</h1>
      <p>{t("auth.code.body", { minutes: String(pending.minutes) })}</p>
      {error && <p className="error" id="error" role="alert">{t(`auth.error.${error}`)}</p>}
      <form action={enterCode}>
        <label htmlFor="code">{t("auth.code.label")}</label>
        <input
          id="code"
          name="code"
          type="text"
          inputMode="numeric"
          autoComplete="one-time-code"
          maxLength={20}
          required
          aria-describedby={error && "error"}
        />
        <SubmitButton label={t("auth.code.submit")} busyLabel={t("auth.loading")} />
      </form>
      {/* A full navigation, so the router cache cannot replay an old sign-in state. */}
      <a className="button" href="/entrar">{t("auth.code.again")}</a>
    </main>
  );
}
