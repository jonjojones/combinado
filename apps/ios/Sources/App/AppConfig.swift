import Foundation

struct AppConfig {
    let displayName: String
    let apiBaseURL: URL

    init(bundle: Bundle) {
        guard
            let name = bundle.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String,
            let raw = bundle.object(forInfoDictionaryKey: "APIBaseURL") as? String,
            let url = URL(string: raw), url.host() != nil
        else { preconditionFailure("The app configuration is incomplete") }

        displayName = name
        apiBaseURL = url
    }
}
