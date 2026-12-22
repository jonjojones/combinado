import Foundation

struct AppConfig {
    let displayName: String
    let apiBaseURL: URL
    /// Where share links open. Configuration until the domain is chosen (D1).
    let webBaseURL: URL

    init(bundle: Bundle) {
        guard
            let name = bundle.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String,
            let raw = bundle.object(forInfoDictionaryKey: "APIBaseURL") as? String,
            let url = URL(string: raw), url.host() != nil,
            let rawWeb = bundle.object(forInfoDictionaryKey: "WebBaseURL") as? String,
            let web = URL(string: rawWeb), web.host() != nil
        else { preconditionFailure("The app configuration is incomplete") }

        displayName = name
        apiBaseURL = url
        webBaseURL = web
    }
}
