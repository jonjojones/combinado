import XCTest

/// Needs the local API and database: make db migrate api
final class LiveHealthTests: XCTestCase {
    @MainActor
    func testAppShowsLiveHealth() {
        let app = XCUIApplication()
        app.launch()
        XCTAssertTrue(app.staticTexts["Tudo funcionando"].waitForExistence(timeout: 20))
        XCTAssertTrue(app.staticTexts["Versão 0.1.0"].exists)
    }
}
