import { t } from "../../../lib/strings";

export default function NotMe() {
  return (
    <main>
      <h1>{t("invitation.title")}</h1>
      <p role="status">{t("invitation.not_me_done")}</p>
    </main>
  );
}
