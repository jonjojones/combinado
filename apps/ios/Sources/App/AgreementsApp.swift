import SwiftUI

@main
struct AgreementsApp: App {
    private let config = AppConfig(bundle: .main)
    private let sessions = KeychainSessionStore(service: "\(Bundle.main.bundleIdentifier ?? "agreements").session")

    init() {
        forgetSessionOfPreviousInstall(store: sessions)
    }

    var body: some Scene {
        WindowGroup {
            HomeView(
                title: config.displayName,
                model: HealthModel(checker: APIHealthChecker(baseURL: config.apiBaseURL)),
                auth: AuthModel(service: APIAuthService(baseURL: config.apiBaseURL), store: sessions),
                agreements: AgreementListModel(service: APIAgreementsService(
                    baseURL: config.apiBaseURL, webURL: config.webBaseURL, store: sessions))
            )
            .environment(\.locale, Locale(identifier: "pt_BR"))
        }
    }
}
