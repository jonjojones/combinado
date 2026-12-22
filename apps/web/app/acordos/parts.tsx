import type { Role, Terms } from "@agreements/api-client";
import { t, type StringKey } from "../../lib/strings";
import { amountInput, changes, type DisplayStatus, formatAmount, formatDate, myName, otherName } from "../../lib/terms";
import { SubmitButton } from "../submit-button";

export function Status({ status }: { status: DisplayStatus }) {
  return <span className={`status status-${status}`}>{t(`status.${status}`)}</span>;
}

export function Problem({ error }: { error?: StringKey }) {
  if (!error) return null;
  return (
    <p className="error" id="error" role="alert">
      {t(error)}
    </p>
  );
}

/** The terms in plain language: the same words both people review. */
export function Summary({ terms }: { terms: Terms }) {
  return (
    <div className="summary">
      <p>{t("review.parties", { creator: terms.creator_name || "—", invitee: terms.invitee_name || "—" })}</p>
      <blockquote>{terms.what || "—"}</blockquote>
      <ul>
        <li>{terms.due === "date" ? t("review.due_date", { date: formatDate(terms.due_date) }) : t("review.due_none")}</li>
        {terms.amount_cents > 0 && <li>{t("review.amount", { amount: formatAmount(terms.amount_cents) })}</li>}
        {terms.done_when && <li>{t("review.done_when", { text: terms.done_when })}</li>}
      </ul>
    </div>
  );
}

/** Every changed field, before and after, so no change is hidden. */
export function Changes({ before, after, role }: { before: Terms; after: Terms; role: Role }) {
  const list = changes(before, after);
  if (list.length === 0) return <p>{t("change.none")}</p>;
  const label = (field: keyof Terms): StringKey => {
    if (field === "creator_name") return role === "creator" ? "terms.your_name" : "terms.other_name";
    if (field === "invitee_name") return role === "creator" ? "terms.other_name" : "terms.your_name";
    if (field === "what") return "terms.what";
    if (field === "done_when") return "terms.done_when";
    if (field === "due") return "terms.due";
    return "terms.amount";
  };
  return (
    <dl className="changes">
      {list.map((c) => (
        <div key={c.field}>
          <dt>{t(label(c.field))}</dt>
          <dd>
            <span className="before">
              {t("change.before")}: <del>{c.before || "—"}</del>
            </span>
            <span className="after">
              {t("change.after")}: <ins>{c.after || "—"}</ins>
            </span>
          </dd>
        </div>
      ))}
    </dl>
  );
}

export function TermsForm({
  terms,
  role,
  action,
  problems = [],
}: {
  terms: Terms;
  role: Role;
  action: (form: FormData) => Promise<void>;
  problems?: { field: string; key: StringKey }[];
}) {
  const problem = (field: string) => problems.find((p) => p.field === field);
  const described = (field: string) => (problem(field) ? `${field}-problem` : undefined);
  const note = (field: string) => {
    const p = problem(field);
    return p ? (
      <span className="field-error" id={`${field}-problem`}>
        {t(p.key)}
      </span>
    ) : null;
  };
  const mine = role === "creator" ? "creator_name" : "invitee_name";
  const theirs = role === "creator" ? "invitee_name" : "creator_name";
  return (
    <form action={action}>
      <label htmlFor="your_name">{t("terms.your_name")}</label>
      <input id="your_name" name="your_name" defaultValue={myName(terms, role)} maxLength={80} autoComplete="name" aria-describedby={described(mine)} />
      {note(mine)}

      <label htmlFor="other_name">{t("terms.other_name")}</label>
      <input id="other_name" name="other_name" defaultValue={otherName(terms, role)} maxLength={80} autoComplete="off" aria-describedby={described(theirs)} />
      {note(theirs)}

      <label htmlFor="what">{t("terms.what")}</label>
      <span className="hint" id="what-hint">{t("terms.what_hint")}</span>
      <textarea id="what" name="what" defaultValue={terms.what} maxLength={2000} rows={5} aria-describedby={["what-hint", described("what")].filter(Boolean).join(" ")} />
      {note("what")}

      <label htmlFor="done_when">{t("terms.done_when")}</label>
      <span className="hint" id="done-hint">{t("terms.done_when_hint")}</span>
      <textarea id="done_when" name="done_when" defaultValue={terms.done_when} maxLength={500} rows={2} aria-describedby={["done-hint", described("done_when")].filter(Boolean).join(" ")} />
      {note("done_when")}

      <fieldset aria-describedby={described("due") ?? described("due_date")}>
        <legend>{t("terms.due")}</legend>
        <label className="choice">
          <input type="radio" name="due" value="date" defaultChecked={terms.due === "date"} /> {t("terms.due_date")}
        </label>
        <label className="choice">
          <input type="radio" name="due" value="no_date" defaultChecked={terms.due === "no_date"} /> {t("terms.due_none")}
        </label>
        <label htmlFor="due_date">{t("terms.due_date_label")}</label>
        <input id="due_date" name="due_date" type="date" defaultValue={terms.due_date} />
        {note("due")}
        {note("due_date")}
      </fieldset>

      <label htmlFor="amount">{t("terms.amount")}</label>
      <span className="hint" id="amount-hint">{t("terms.amount_hint")}</span>
      <input id="amount" name="amount" inputMode="decimal" defaultValue={amountInput(terms.amount_cents)} placeholder="0,00" maxLength={20} aria-describedby="amount-hint" />
      {note("amount_cents")}

      <p className="hint">{t("terms.private")}</p>
      <div className="actions">
        <SubmitButton label={t("terms.review")} busyLabel={t("common.loading")} name="next" value="review" />
        <SubmitButton label={t("terms.save")} busyLabel={t("common.loading")} name="next" value="save" secondary />
      </div>
    </form>
  );
}

/** The two affirmations a person makes when accepting. Their texts are versioned by the API. */
export function Affirmations() {
  return (
    <fieldset className="affirm">
      <label className="choice">
        <input type="checkbox" name="adult" required /> {t("accept.adult")}
      </label>
      <label className="choice">
        <input type="checkbox" name="method" required /> {t("accept.method")}
      </label>
    </fieldset>
  );
}

export function ReportForm({ action }: { action: (form: FormData) => Promise<void> }) {
  return (
    <form action={action}>
      <p>{t("report.body")}</p>
      <fieldset>
        <legend>{t("report.reason")}</legend>
        {(["spam", "abuse", "scam", "other"] as const).map((reason) => (
          <label className="choice" key={reason}>
            <input type="radio" name="reason" value={reason} required /> {t(`report.reason.${reason}`)}
          </label>
        ))}
      </fieldset>
      <SubmitButton label={t("report.submit")} busyLabel={t("common.loading")} />
    </form>
  );
}
