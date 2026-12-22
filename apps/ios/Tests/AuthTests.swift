import Foundation
import HTTPTypes
import OpenAPIRuntime
import Testing
@testable import Agreements

private final class FixtureBundle {}

private func fixture(_ name: String) throws -> Data {
    let url = try #require(Bundle(for: FixtureBundle.self).url(forResource: name, withExtension: "json"))
    return try Data(contentsOf: url)
}

private actor Recorder {
    private(set) var authorization: String?
    private(set) var body = ""

    func record(_ authorization: String?, _ body: String) {
        self.authorization = authorization
        self.body = body
    }
}

private struct Stub: ClientTransport {
    let status: Int
    let body: Data
    var recorder = Recorder()

    func send(
        _ request: HTTPRequest, body requestBody: HTTPBody?, baseURL: URL, operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var sent = ""
        if let requestBody { sent = try await String(collecting: requestBody, upTo: 4096) }
        await recorder.record(request.headerFields[.authorization], sent)
        var response = HTTPResponse(status: .init(code: status))
        response.headerFields[.contentType] = "application/json"
        return (response, status == 204 ? nil : HTTPBody(body))
    }
}

private func service(_ stub: Stub) throws -> APIAuthService {
    APIAuthService(baseURL: try #require(URL(string: "http://api.test")), transport: stub)
}

@Test func decodesAuthFixtures() async throws {
    let pending = try await service(Stub(status: 202, body: fixture("auth.challenge"))).start(email: "a@example.com")
    #expect(pending.minutes == 10)
    let token = try await service(Stub(status: 201, body: fixture("auth.created_session")))
        .finish(challengeID: "id", code: "123456")
    #expect(token == "fixture-token-not-a-credential")
    #expect(try await service(Stub(status: 200, body: fixture("auth.session"))).check(token: "t") == .valid)
}

@Test func sendsBearerTokenAndCleansPastedCode() async throws {
    let session = Stub(status: 200, body: try fixture("auth.session"))
    _ = try await service(session).check(token: "abc")
    #expect(await session.recorder.authorization == "Bearer abc")

    let created = Stub(status: 201, body: try fixture("auth.created_session"))
    _ = try await service(created).finish(challengeID: "id", code: " 123 4-56 ")
    #expect(await created.recorder.body.contains("\"123456\""))
    #expect(await created.recorder.authorization == nil)
}

@Test func mapsErrorsAndTellsOutageFromSignOut() async throws {
    let body = try fixture("error.invalid_code")
    await #expect(throws: AuthError.invalidCode) {
        try await service(Stub(status: 401, body: body)).finish(challengeID: "id", code: "1")
    }
    await #expect(throws: AuthError.tooManyRequests) {
        try await service(Stub(status: 429, body: body)).start(email: "a")
    }
    #expect(try await service(Stub(status: 401, body: body)).check(token: "t") == .invalid)
    #expect(try await service(Stub(status: 500, body: body)).check(token: "t") == .unknown)
}

@MainActor
private final class FakeStore: SessionStoring {
    nonisolated(unsafe) var token: String?
    nonisolated(unsafe) var failsToSave = false

    nonisolated func read() throws -> String? { token }
    nonisolated func clear() throws { token = nil }
    nonisolated func save(_ token: String) throws {
        if failsToSave { throw SessionStoreError() }
        self.token = token
    }
}

private actor Revoked {
    private(set) var tokens: [String] = []
    func add(_ token: String) { tokens.append(token) }
}

private struct FakeService: AuthServicing {
    var result: SessionCheck = .valid
    var delay: Duration = .zero
    var answerDelay: Duration = .zero
    var revoked = Revoked()

    func start(email: String) async throws(AuthError) -> PendingCode {
        try? await Task.sleep(for: answerDelay)
        return PendingCode(challengeID: "id", minutes: 10)
    }
    func finish(challengeID: String, code: String) async throws(AuthError) -> String {
        try? await Task.sleep(for: answerDelay)
        return "new"
    }
    func check(token: String) async -> SessionCheck {
        try? await Task.sleep(for: delay)
        return result
    }
    func revoke(token: String) async { await revoked.add(token) }
}

@MainActor
@Test func outageKeepsTheSessionAndRejectionClearsIt() async {
    let store = FakeStore()
    store.token = "old"
    let offline = AuthModel(service: FakeService(result: .unknown), store: store)
    await offline.refresh()
    #expect(offline.account == .unknown && store.token == "old")

    let rejected = AuthModel(service: FakeService(result: .invalid), store: store)
    await rejected.refresh()
    #expect(rejected.account == .signedOut && store.token == nil)
}

@MainActor
@Test func staleCheckCannotUndoANewSignIn() async throws {
    let store = FakeStore()
    store.token = "old"
    let model = AuthModel(service: FakeService(result: .invalid, delay: .milliseconds(300)), store: store)
    let check = Task { await model.refresh() }
    try await Task.sleep(for: .milliseconds(50))
    await model.sendCode(to: "a@example.com")
    await model.enter(code: "123456")
    await check.value
    #expect(model.account == .signedIn && store.token == "new")
}

@MainActor
@Test func cancelWhileCheckingTheCodeStoresNothingAndRevokes() async throws {
    let store = FakeStore()
    let service = FakeService(answerDelay: .milliseconds(300))
    let slow = AuthModel(service: service, store: store)
    await slow.refresh()
    slow.beginSignIn()
    await slow.sendCode(to: "a@example.com")
    let entering = Task { await slow.enter(code: "123456") }
    try await Task.sleep(for: .milliseconds(50))
    slow.cancelSignIn() // also what a swipe-down does, through the sheet's onDismiss
    await entering.value
    #expect(slow.account == .signedOut && !slow.showingSignIn && store.token == nil)
    #expect(await service.revoked.tokens == ["new"])
}

@MainActor
@Test func lateCodeRequestAfterCancelLeavesNoPendingCode() async throws {
    let model = AuthModel(service: FakeService(answerDelay: .milliseconds(200)), store: FakeStore())
    model.beginSignIn()
    let sending = Task { await model.sendCode(to: "a@example.com") }
    try await Task.sleep(for: .milliseconds(50))
    model.cancelSignIn()
    model.beginSignIn()
    await sending.value
    #expect(model.pending == nil && !model.busy)
}

@MainActor
@Test func tokenThatCannotBeStoredIsRevoked() async {
    let store = FakeStore()
    store.failsToSave = true
    let service = FakeService()
    let model = AuthModel(service: service, store: store)
    await model.sendCode(to: "a@example.com")
    await model.enter(code: "123456")
    #expect(model.error == .storage && model.account != .signedIn)
    #expect(await service.revoked.tokens == ["new"])
}

@Test func keychainRoundTrips() throws {
    let store = KeychainSessionStore(service: "dev.local.agreements.tests.\(UUID().uuidString)")
    #expect(try store.read() == nil)
    try store.save("one")
    try store.save("two")
    #expect(try store.read() == "two")
    try store.clear()
    #expect(try store.read() == nil)
}
