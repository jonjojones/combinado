import {
  getAcceptVersionUrl,
  getBlockCreatorUrl,
  getCreateAgreementUrl,
  getCreateInvitationChallengeUrl,
  getDeclineVersionUrl,
  getEditDraftUrl,
  getGetAgreementUrl,
  getGetInvitationUrl,
  getListAgreementsUrl,
  getRenewInvitationUrl,
  getReportAgreementUrl,
  getReportInvitationUrl,
  getSendVersionUrl,
  getStartDraftUrl,
  getUnblockCreatorUrl,
  getWithdrawVersionUrl,
  type Agreement,
  type AgreementList,
  type Challenge,
  type FieldProblem,
  type Invitation,
  type InvitationNotice,
  type ReportRequestReason,
  type SentAgreement,
  type Terms,
} from "@agreements/api-client";

// Runs only on the web server. Never log a request or answer from here: they carry terms and tokens.

export type ApiFailure = { ok: false; status: number; code: string; fields?: FieldProblem[] };
export type ApiResult<T> = { ok: true; value: T } | ApiFailure;

const object = (value: unknown): value is Record<string, unknown> => typeof value === "object" && value !== null;
const e = encodeURIComponent;

export class Api {
  constructor(
    private readonly base: string,
    private readonly token: string | undefined,
    private readonly request: typeof fetch = fetch,
  ) {}

  private async call<T>(method: string, path: string, body?: object, valid?: (v: unknown) => boolean): Promise<ApiResult<T>> {
    try {
      const headers: Record<string, string> = {};
      if (body) headers["Content-Type"] = "application/json";
      if (this.token) headers.Authorization = `Bearer ${this.token}`;
      const response = await this.request(new URL(path, this.base), {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
        cache: "no-store",
        signal: AbortSignal.timeout(8000),
      });
      if (response.status === 204) return { ok: true, value: undefined as T };
      const answer: unknown = await response.json();
      if (response.ok && (!valid || valid(answer))) return { ok: true, value: answer as T };
      if (!response.ok && object(answer) && typeof answer.code === "string") {
        const fields = Array.isArray(answer.fields) ? (answer.fields as FieldProblem[]) : undefined;
        return { ok: false, status: response.status, code: answer.code, fields };
      }
    } catch {
      // Falls through: there is nothing safe to log.
    }
    return { ok: false, status: 0, code: "connection" };
  }

  list() {
    return this.call<AgreementList>("GET", getListAgreementsUrl(), undefined, (v) => object(v) && Array.isArray(v.items));
  }
  create(terms: Terms) {
    return this.call<Agreement>("POST", getCreateAgreementUrl(), { terms }, isAgreement);
  }
  get(id: string) {
    return this.call<Agreement>("GET", getGetAgreementUrl(e(id)), undefined, isAgreement);
  }
  startDraft(id: string) {
    return this.call<Agreement>("POST", getStartDraftUrl(e(id)), undefined, isAgreement);
  }
  edit(id: string, version: string, terms: Terms) {
    return this.call<Agreement>("PUT", getEditDraftUrl(e(id), e(version)), terms, isAgreement);
  }
  send(id: string, version: string, adult: boolean, method: boolean, inviteeEmail?: string) {
    const body = { adult_affirmed: adult, method_affirmed: method, ...(inviteeEmail ? { invitee_email: inviteeEmail } : {}) };
    return this.call<SentAgreement>("POST", getSendVersionUrl(e(id), e(version)), body, (v) => object(v) && isAgreement(v.agreement));
  }
  accept(id: string, version: string, adult: boolean, method: boolean) {
    const body = { adult_affirmed: adult, method_affirmed: method };
    return this.call<Agreement>("POST", getAcceptVersionUrl(e(id), e(version)), body, isAgreement);
  }
  decline(id: string, version: string) {
    return this.call<Agreement>("POST", getDeclineVersionUrl(e(id), e(version)), undefined, isAgreement);
  }
  withdraw(id: string, version: string) {
    return this.call<Agreement>("POST", getWithdrawVersionUrl(e(id), e(version)), undefined, isAgreement);
  }
  renewInvitation(id: string) {
    return this.call<Invitation>("POST", getRenewInvitationUrl(e(id)), undefined, (v) => object(v) && typeof v.token === "string");
  }
  block(id: string, on: boolean) {
    return this.call<void>(on ? "PUT" : "DELETE", on ? getBlockCreatorUrl(e(id)) : getUnblockCreatorUrl(e(id)));
  }
  report(id: string, reason: ReportRequestReason) {
    return this.call<void>("POST", getReportAgreementUrl(e(id)), { reason });
  }
  invitation(token: string) {
    return this.call<InvitationNotice>("GET", getGetInvitationUrl(e(token)), undefined, (v) => object(v) && typeof v.state === "string");
  }
  invitationCode(token: string) {
    return this.call<Challenge>("POST", getCreateInvitationChallengeUrl(e(token)), undefined, (v) => object(v) && typeof v.challenge_id === "string");
  }
  reportInvitation(token: string, reason: ReportRequestReason) {
    return this.call<void>("POST", getReportInvitationUrl(e(token)), { reason });
  }
}

function isAgreement(v: unknown): v is Agreement {
  return object(v) && typeof v.id === "string" && Array.isArray(v.versions) && Array.isArray(v.events);
}

export const reportReasons = ["spam", "abuse", "scam", "other"] as const satisfies readonly ReportRequestReason[];

export function isReason(value: unknown): value is ReportRequestReason {
  return reportReasons.some((r) => r === value);
}
