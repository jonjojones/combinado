import Foundation

/// The pt-BR strings shared by every client (packages/shared/strings/pt-BR.json).
enum Copy {
    enum Key: String, CaseIterable {
        case tagline
        case healthTitle = "health.title"
        case healthLoading = "health.loading"
        case healthOK = "health.ok"
        case healthDegraded = "health.degraded"
        case healthUnreachable = "health.unreachable"
        case healthVersion = "health.version"
        case healthRetry = "health.retry"
        case authStart = "auth.start"
        case authEmailTitle = "auth.email.title"
        case authEmailBody = "auth.email.body"
        case authEmailLabel = "auth.email.label"
        case authEmailSubmit = "auth.email.submit"
        case authSafety = "auth.safety"
        case authAdults = "auth.adults"
        case authCodeTitle = "auth.code.title"
        case authCodeBody = "auth.code.body"
        case authCodeLabel = "auth.code.label"
        case authCodeSubmit = "auth.code.submit"
        case authCodeAgain = "auth.code.again"
        case authCancel = "auth.cancel"
        case authLoading = "auth.loading"
        case authSessionTitle = "auth.session.title"
        case authSessionSignedIn = "auth.session.signed_in"
        case authSessionChannel = "auth.session.channel"
        case authSessionUnknown = "auth.session.unknown"
        case authSignOut = "auth.sign_out"
        case authErrorInvalidEmail = "auth.error.invalid_email"
        case authErrorInvalidCode = "auth.error.invalid_code"
        case authErrorTooManyRequests = "auth.error.too_many_requests"
        case authErrorUnavailable = "auth.error.unavailable"
        case authErrorConnection = "auth.error.connection"
        case authErrorStorage = "auth.error.storage"
    }

    static let table: [String: String] = {
        guard
            let url = Bundle.main.url(forResource: "pt-BR", withExtension: "json"),
            let data = try? Data(contentsOf: url),
            let table = try? JSONDecoder().decode([String: String].self, from: data)
        else { return [:] }
        return table
    }()

    static func text(_ key: Key, _ values: [String: String] = [:]) -> String {
        values.reduce(table[key.rawValue] ?? key.rawValue) { text, value in
            text.replacingOccurrences(of: "{\(value.key)}", with: value.value)
        }
    }
}
