import Foundation
import Observation
import OpenAPIRuntime
import OpenAPIURLSession

enum HealthState: Equatable, Sendable {
    case loading
    case ok(version: String)
    case degraded(version: String)
    case unreachable
}

protocol HealthChecking: Sendable {
    func check() async -> HealthState
}

struct APIHealthChecker: HealthChecking {
    private let client: Client

    init(baseURL: URL, transport: (any ClientTransport)? = nil) {
        client = Client(serverURL: baseURL, transport: transport ?? privateTransport())
    }

    func check() async -> HealthState {
        do {
            switch try await client.getHealth() {
            case .ok(let response): return Self.state(try response.body.json)
            case .serviceUnavailable(let response): return Self.state(try response.body.json)
            default: return .unreachable
            }
        } catch {
            // Never log the error: URLs and bodies can carry private data.
            return .unreachable
        }
    }

    private static func state(_ body: Components.Schemas.Health) -> HealthState {
        switch body.status {
        case .ok: .ok(version: body.version)
        case .degraded: .degraded(version: body.version)
        }
    }
}

/// No disk cache and no cookies.
func privateTransport() -> any ClientTransport {
    let configuration = URLSessionConfiguration.ephemeral
    configuration.urlCache = nil
    configuration.httpCookieStorage = nil
    configuration.timeoutIntervalForRequest = 5
    return URLSessionTransport(configuration: .init(session: URLSession(configuration: configuration)))
}

@MainActor
@Observable
final class HealthModel {
    private(set) var state: HealthState = .loading
    private let checker: any HealthChecking

    init(checker: any HealthChecking) {
        self.checker = checker
    }

    func refresh() async {
        state = .loading
        state = await checker.check()
    }
}

extension HealthState {
    var isOK: Bool {
        if case .ok = self { return true }
        return false
    }
}
