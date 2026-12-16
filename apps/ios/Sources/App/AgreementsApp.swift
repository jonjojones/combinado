import SwiftUI

@main
struct AgreementsApp: App {
    private let config = AppConfig(bundle: .main)

    var body: some Scene {
        WindowGroup {
            HomeView(
                title: config.displayName,
                model: HealthModel(checker: APIHealthChecker(baseURL: config.apiBaseURL))
            )
            .environment(\.locale, Locale(identifier: "pt_BR"))
        }
    }
}
