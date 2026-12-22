import XCTest

/// Needs the local API and database: make db migrate api
final class LiveHealthTests: XCTestCase {
    /// A healthy service shows no status card: only trouble is worth a person's attention.
    @MainActor
    func testHealthyAppShowsNoConnectionWarning() {
        let app = XCUIApplication()
        app.launch()
        let account = app.buttons["auth.start"].waitForExistence(timeout: 20) || app.buttons["auth.signOut"].exists
        XCTAssertTrue(account)
        XCTAssertFalse(app.staticTexts["Conexão com o servidor"].exists)
        XCTAssertFalse(app.staticTexts["Não foi possível conectar"].exists)
    }
}
