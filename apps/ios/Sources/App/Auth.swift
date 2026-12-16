import Foundation
import HTTPTypes
import OpenAPIRuntime

struct PendingCode: Equatable, Sendable {
    let challengeID: String
    let minutes: Int
}

enum AuthError: Error, Equatable, Sendable {
    case invalidEmail, invalidCode, tooManyRequests, unavailable, connection, storage
}

enum SessionCheck: Equatable, Sendable {
    case valid, invalid
    /// An outage must not look like being signed out.
    case unknown
}

protocol AuthServicing: Sendable {
    func start(email: String) async throws(AuthError) -> PendingCode
    func finish(challengeID: String, code: String) async throws(AuthError) -> String
    func check(token: String) async -> SessionCheck
    func revoke(token: String) async
}

/// Errors from here are never logged: they can carry an email, code or token.
struct APIAuthService: AuthServicing {
    private let baseURL: URL
    private let transport: any ClientTransport

    init(baseURL: URL, transport: (any ClientTransport)? = nil) {
        self.baseURL = baseURL
        self.transport = transport ?? privateTransport()
    }

    private func client(token: String? = nil) -> Client {
        Client(
            serverURL: baseURL,
            transport: transport,
            middlewares: token.map { [BearerMiddleware(token: $0)] } ?? []
        )
    }

    func start(email: String) async throws(AuthError) -> PendingCode {
        do {
            let output = try await client().createEmailChallenge(body: .json(.init(email: email)))
            switch output {
            case .accepted(let response):
                let body = try response.body.json
                return PendingCode(challengeID: body.challengeId, minutes: body.expiresInSeconds / 60)
            case .badRequest: throw AuthError.invalidEmail
            case .tooManyRequests: throw AuthError.tooManyRequests
            case .serviceUnavailable: throw AuthError.unavailable
            default: throw AuthError.connection
            }
        } catch let error as AuthError {
            throw error
        } catch {
            throw .connection
        }
    }

    func finish(challengeID: String, code: String) async throws(AuthError) -> String {
        do {
            let digits = code.filter { !$0.isWhitespace && $0 != "-" } // pasted codes often carry them
            let output = try await client().createSession(body: .json(.init(challengeId: challengeID, code: digits)))
            switch output {
            case .created(let response): return try response.body.json.token
            case .badRequest, .unauthorized: throw AuthError.invalidCode
            case .serviceUnavailable: throw AuthError.unavailable
            default: throw AuthError.connection
            }
        } catch let error as AuthError {
            throw error
        } catch {
            throw .connection
        }
    }

    func check(token: String) async -> SessionCheck {
        do {
            switch try await client(token: token).getSession() {
            case .ok(let response):
                _ = try response.body.json
                return .valid
            case .unauthorized: return .invalid
            default: return .unknown
            }
        } catch {
            return .unknown
        }
    }

    func revoke(token: String) async {
        // If this fails, the device still forgets the token and the session expires by itself.
        _ = try? await client(token: token).revokeSession()
    }
}

private struct BearerMiddleware: ClientMiddleware {
    let token: String

    func intercept(
        _ request: HTTPRequest, body: HTTPBody?, baseURL: URL, operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var request = request
        request.headerFields[.authorization] = "Bearer \(token)"
        return try await next(request, body, baseURL)
    }
}
