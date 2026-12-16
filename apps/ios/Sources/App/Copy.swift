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
