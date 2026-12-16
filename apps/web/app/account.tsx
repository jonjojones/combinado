import type { SessionState } from "../lib/auth";
import { t } from "../lib/strings";
import { signOut } from "./auth-actions";
import { SubmitButton } from "./submit-button";

export function Account({ state }: { state: SessionState }) {
  return (
    <section aria-labelledby="account-title">
      <h2 id="account-title">{t("auth.session.title")}</h2>
      {state.kind === "signed_out" && (
        <a className="button" href="/entrar">{t("auth.start")}</a>
      )}
      {state.kind === "signed_in" && (
        <>
          <p role="status">{t("auth.session.signed_in")}</p>
          <p>{t("auth.session.channel")}</p>
        </>
      )}
      {state.kind === "unknown" && <p role="status">{t("auth.session.unknown")}</p>}
      {state.kind !== "signed_out" && (
        <form action={signOut}>
          <SubmitButton label={t("auth.sign_out")} busyLabel={t("auth.loading")} />
        </form>
      )}
    </section>
  );
}
