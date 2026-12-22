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

private actor Seen {
    private(set) var requests: [HTTPRequest] = []
    func add(_ r: HTTPRequest) { requests.append(r) }
}

private struct Answer: ClientTransport {
    let status: Int
    let body: Data?
    var seen = Seen()

    func send(
        _ request: HTTPRequest, body _: HTTPBody?, baseURL: URL, operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        await seen.add(request)
        var response = HTTPResponse(status: .init(code: status))
        response.headerFields[.contentType] = "application/json"
        return (response, body.map { HTTPBody($0) })
    }
}

private struct TokenStore: SessionStoring {
    var token: String? = "t"
    func read() throws -> String? { token }
    func save(_ token: String) throws {}
    func clear() throws {}
}

private func service(_ answer: Answer, token: String? = "t") throws -> APIAgreementsService {
    APIAgreementsService(
        baseURL: try #require(URL(string: "http://api.test")),
        webURL: try #require(URL(string: "https://web.test")),
        store: TokenStore(token: token),
        transport: answer
    )
}

@Test func decodesAgreementFixtures() async throws {
    let a = try await service(Answer(status: 200, body: fixture("agreement"))).get("x")
    #expect(a.role == .invitee && a.changePending && a.versions.count == 2)
    #expect(a.offer?.number == 2 && a.current?.number == 1 && !a.needsResponse && a.status == .changed)

    let list = try await service(Answer(status: 200, body: fixture("agreement.list"))).list()
    #expect(list.count == 2 && list[0].status == .changed && list[1].status == .draft)

    let sent = try await service(Answer(status: 200, body: fixture("agreement.sent")))
        .send("x", version: "v", adult: true, method: true, inviteeEmail: "b@example.com")
    #expect(sent.link?.absoluteString == "https://web.test/c/fixture-link-not-a-secret-000000000000000000")
    #expect(sent.agreement.status == .awaitingOther)
}

@Test func mapsErrorCodesAndFieldsNeverMessages() async throws {
    let refusing = try service(Answer(status: 400, body: fixture("error.invalid_terms")))
    do throws(AgreementError) {
        _ = try await refusing.edit("x", version: "v", terms: .empty)
        Issue.record("expected an error")
    } catch {
        #expect(error == AgreementError.invalidTerms([.init(field: "what", problem: .required), .init(field: "due", problem: .required)]))
    }
    await #expect(throws: AgreementError.notFound) {
        try await service(Answer(status: 404, body: fixture("error.not_found"))).get("x")
    }
    await #expect(throws: AgreementError.connection) {
        try await service(Answer(status: 200, body: Data("{}".utf8))).get("x")
    }
    await #expect(throws: AgreementError.unauthenticated) {
        try await service(Answer(status: 200, body: nil), token: nil).list()
    }
}

@Test func sendsTheTokenAndEncodesPathValues() async throws {
    let answer = Answer(status: 204, body: nil)
    try await service(answer).block("a/b", on: true)
    let request = try #require(await answer.seen.requests.first)
    #expect(request.headerFields[.authorization] == "Bearer t")
    #expect(request.method == .put && request.path == "/v1/agreements/a%2Fb/block")
}

@Test func readsBrazilianAmountsWithoutGuessing() {
    #expect(Money.cents(from: "") == 0)
    #expect(Money.cents(from: "150") == 15000)
    #expect(Money.cents(from: "R$ 1.500,50") == 150050)
    #expect(Money.cents(from: "150,5") == 15050)
    for bad in ["abc", "1,234", "1.50", "-5", "999999999999"] {
        #expect(Money.cents(from: bad) == nil)
    }
    #expect(Money.field(150050) == "1500,50")
    #expect(CalendarDate.text("2027-01-09") == "09/01/2027")
    #expect(CalendarDate.date("2027-01-09").map(CalendarDate.ymd) == "2027-01-09")
}

@Test func listsEveryChangedFieldFromThisPersonsSide() throws {
    let before = Terms(creatorName: "Ana", inviteeName: "Bruno", what: "a", doneWhen: "", due: "date",
                       dueDate: "2027-01-09", amountCents: 100, currency: "BRL")
    var after = before
    after.inviteeName = "Bruno S."
    after.dueDate = "2027-01-10"
    let list = changes(from: before, to: after, role: .invitee)
    #expect(list.map(\.label) == [.termsYourName, .termsDue])
    #expect(list[1].before == "09/01/2027" && list[1].after == "10/01/2027")
    #expect(changes(from: before, to: before, role: .creator).isEmpty)
}
