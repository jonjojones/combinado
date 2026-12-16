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

private struct StubTransport: ClientTransport {
    let status: Int
    let body: Data

    func send(
        _ request: HTTPRequest, body _: HTTPBody?, baseURL: URL, operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var response = HTTPResponse(status: .init(code: status))
        response.headerFields[.contentType] = "application/json"
        return (response, HTTPBody(body))
    }
}

private func check(_ status: Int, _ body: Data) async throws -> HealthState {
    let url = try #require(URL(string: "http://api.test"))
    return await APIHealthChecker(baseURL: url, transport: StubTransport(status: status, body: body)).check()
}

@Test func decodesHealthyFixture() async throws {
    #expect(try await check(200, fixture("health.ok")) == .ok(version: "0.1.0"))
}

@Test func decodesDegradedFixture() async throws {
    #expect(try await check(503, fixture("health.degraded")) == .degraded(version: "0.1.0"))
}

@Test func decodesErrorFixture() throws {
    let error = try JSONDecoder().decode(Components.Schemas._Error.self, from: fixture("error.not_found"))
    #expect(error.code == "not_found")
}

@Test func failsClosedOnUnexpectedAnswers() async throws {
    #expect(try await check(200, Data("{}".utf8)) == .unreachable)
    #expect(try await check(500, fixture("error.not_found")) == .unreachable)
}

@Test func everyStringIsInTheSharedFile() {
    for key in Copy.Key.allCases {
        #expect(Copy.table[key.rawValue] != nil, "missing \(key.rawValue)")
    }
}

@Test func copyMakesNoProhibitedClaim() throws {
    let claims = try JSONDecoder().decode([String].self, from: fixture("prohibited-claims"))
    let copy = Copy.table.values.joined(separator: "\n").lowercased()
    for claim in claims {
        #expect(!copy.contains(claim))
    }
}
