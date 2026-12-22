import Foundation
import HTTPTypes
import OpenAPIRuntime

typealias Agreement = Components.Schemas.Agreement
typealias AgreementSummary = Components.Schemas.AgreementSummary
typealias Terms = Components.Schemas.Terms
typealias Version = Components.Schemas.Version
typealias AgreementEvent = Components.Schemas.Event
typealias Role = Components.Schemas.Role
typealias FieldProblem = Components.Schemas.FieldProblem
typealias ReportReason = Components.Schemas.ReportRequest.ReasonPayload

enum AgreementError: Error, Equatable, Sendable {
    case unauthenticated, notFound, conflict, closed, noChange, invitationRefused, invitationClosed
    case inviteeEmailRequired, invalidEmail, adultRequired, methodRequired, tooManyRequests, unavailable, connection, storage
    case invalidTerms([FieldProblem])

    /// Only stable codes from the API, never its message.
    init(code: String, fields: [FieldProblem]) {
        switch code {
        case "unauthenticated": self = .unauthenticated
        case "not_found": self = .notFound
        case "not_draft", "not_open", "stale_draft", "content_unavailable", "not_allowed": self = .conflict
        case "closed": self = .closed
        case "no_change": self = .noChange
        case "invitation_refused": self = .invitationRefused
        case "invitation_closed": self = .invitationClosed
        case "invitee_email_required": self = .inviteeEmailRequired
        case "invalid_email": self = .invalidEmail
        case "adult_required": self = .adultRequired
        case "method_required": self = .methodRequired
        case "too_many_requests": self = .tooManyRequests
        case "unavailable", "sign_in_unavailable": self = .unavailable
        case "invalid_terms": self = .invalidTerms(fields)
        default: self = .connection
        }
    }
}

struct SentResult: Sendable {
    let agreement: Agreement
    /// The share link, shown once. Never logged or stored.
    let link: URL?
}

protocol AgreementsServicing: Sendable {
    func list() async throws(AgreementError) -> [AgreementSummary]
    func create(_ terms: Terms) async throws(AgreementError) -> Agreement
    func get(_ id: String) async throws(AgreementError) -> Agreement
    func startDraft(_ id: String) async throws(AgreementError) -> Agreement
    func edit(_ id: String, version: String, terms: Terms) async throws(AgreementError) -> Agreement
    func send(_ id: String, version: String, adult: Bool, method: Bool, inviteeEmail: String?) async throws(AgreementError) -> SentResult
    func accept(_ id: String, version: String, adult: Bool, method: Bool) async throws(AgreementError) -> Agreement
    func decline(_ id: String, version: String) async throws(AgreementError) -> Agreement
    func withdraw(_ id: String, version: String) async throws(AgreementError) -> Agreement
    func renewLink(_ id: String) async throws(AgreementError) -> URL
    func block(_ id: String, on: Bool) async throws(AgreementError)
    func report(_ id: String, reason: ReportReason) async throws(AgreementError)
}

/// Errors and answers from here are never logged: they carry terms, emails and tokens.
struct APIAgreementsService: AgreementsServicing {
    private let baseURL: URL
    private let webURL: URL
    private let store: any SessionStoring
    private let transport: any ClientTransport

    init(baseURL: URL, webURL: URL, store: any SessionStoring, transport: (any ClientTransport)? = nil) {
        self.baseURL = baseURL
        self.webURL = webURL
        self.store = store
        self.transport = transport ?? privateTransport()
    }

    private func client() throws(AgreementError) -> Client {
        let token: String?
        do {
            token = try store.read()
        } catch {
            throw .storage
        }
        guard let token else { throw .unauthenticated }
        return Client(
            serverURL: baseURL, transport: transport,
            middlewares: [BearerMiddleware(token: token), FailureMiddleware()]
        )
    }

    /// Runs a call; any error answer arrives as an APIFailure thrown by the middleware.
    private func run<T>(_ call: (Client) async throws -> T?) async throws(AgreementError) -> T {
        let client = try client()
        do {
            if let value = try await call(client) { return value }
        } catch let error as ClientError {
            if let failure = error.underlyingError as? APIFailure {
                throw AgreementError(code: failure.code, fields: failure.fields)
            }
        } catch {}
        throw .connection
    }

    func list() async throws(AgreementError) -> [AgreementSummary] {
        try await run { try await $0.listAgreements().ok.body.json.items }
    }

    func create(_ terms: Terms) async throws(AgreementError) -> Agreement {
        try await run { try await $0.createAgreement(body: .json(.init(terms: terms))).created.body.json }
    }

    func get(_ id: String) async throws(AgreementError) -> Agreement {
        try await run { try await $0.getAgreement(path: .init(agreementId: id)).ok.body.json }
    }

    func startDraft(_ id: String) async throws(AgreementError) -> Agreement {
        try await run { try await $0.startDraft(path: .init(agreementId: id)).ok.body.json }
    }

    func edit(_ id: String, version: String, terms: Terms) async throws(AgreementError) -> Agreement {
        try await run {
            try await $0.editDraft(path: .init(agreementId: id, versionId: version), body: .json(terms)).ok.body.json
        }
    }

    func send(_ id: String, version: String, adult: Bool, method: Bool, inviteeEmail: String?) async throws(AgreementError) -> SentResult {
        let body = Components.Schemas.SendRequest(adultAffirmed: adult, methodAffirmed: method, inviteeEmail: inviteeEmail)
        let sent = try await run {
            try await $0.sendVersion(path: .init(agreementId: id, versionId: version), body: .json(body)).ok.body.json
        }
        return SentResult(agreement: sent.agreement, link: sent.invitation.map { shareLink($0.token) })
    }

    func accept(_ id: String, version: String, adult: Bool, method: Bool) async throws(AgreementError) -> Agreement {
        try await run {
            try await $0.acceptVersion(
                path: .init(agreementId: id, versionId: version),
                body: .json(.init(adultAffirmed: adult, methodAffirmed: method))
            ).ok.body.json
        }
    }

    func decline(_ id: String, version: String) async throws(AgreementError) -> Agreement {
        try await run { try await $0.declineVersion(path: .init(agreementId: id, versionId: version)).ok.body.json }
    }

    func withdraw(_ id: String, version: String) async throws(AgreementError) -> Agreement {
        try await run { try await $0.withdrawVersion(path: .init(agreementId: id, versionId: version)).ok.body.json }
    }

    func renewLink(_ id: String) async throws(AgreementError) -> URL {
        let invitation = try await run { try await $0.renewInvitation(path: .init(agreementId: id)).created.body.json }
        return shareLink(invitation.token)
    }

    func block(_ id: String, on: Bool) async throws(AgreementError) {
        try await run { client -> Bool? in
            if on {
                _ = try await client.blockCreator(path: .init(agreementId: id)).noContent
            } else {
                _ = try await client.unblockCreator(path: .init(agreementId: id)).noContent
            }
            return true
        }
    }

    func report(_ id: String, reason: ReportReason) async throws(AgreementError) {
        try await run { client -> Bool? in
            _ = try await client.reportAgreement(path: .init(agreementId: id), body: .json(.init(reason: reason))).noContent
            return true
        }
    }

    private func shareLink(_ token: String) -> URL {
        webURL.appending(path: "c").appending(path: token)
    }
}

/// What an error answer says, without its message.
struct APIFailure: Error, Sendable {
    let status: Int
    let code: String
    let fields: [FieldProblem]
}

/// Turns every error answer into an APIFailure, so callers only handle success.
struct FailureMiddleware: ClientMiddleware {
    private struct Body: Decodable {
        let code: String
        let fields: [FieldProblem]?
    }

    func intercept(
        _ request: HTTPRequest, body: HTTPBody?, baseURL: URL, operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let (response, responseBody) = try await next(request, body, baseURL)
        guard response.status.code >= 400 else { return (response, responseBody) }
        var decoded: Body?
        if let responseBody, let data = try? await Data(collecting: responseBody, upTo: 64 * 1024) {
            decoded = try? JSONDecoder().decode(Body.self, from: data)
        }
        throw APIFailure(status: response.status.code, code: decoded?.code ?? "", fields: decoded?.fields ?? [])
    }
}
