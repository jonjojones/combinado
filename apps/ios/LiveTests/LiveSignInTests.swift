import XCTest

/// Needs the local API with test sign-in: make db migrate api-dev
final class LiveSignInTests: XCTestCase {
    @MainActor
    func testSignInPersistsUntilSignOut() {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launch()

        let start = app.buttons["auth.start"]
        let signOut = app.buttons["auth.signOut"]
        if signOut.waitForExistence(timeout: 5) { signOut.tap() } // left over from an interrupted run
        XCTAssertTrue(start.waitForExistence(timeout: 20))
        start.tap()

        let email = app.textFields["auth.email"]
        XCTAssertTrue(email.waitForExistence(timeout: 10))
        email.tap()
        email.typeText("ios-\(UUID().uuidString.lowercased())@example.com")
        app.buttons["auth.send"].tap()

        let code = app.textFields["auth.code"]
        XCTAssertTrue(code.waitForExistence(timeout: 20))
        attach("code")
        code.tap()
        code.typeText("000000")
        app.buttons["auth.enter"].tap()
        let wrong = app.staticTexts["Código incorreto ou vencido. Confira ou peça outro."]
        XCTAssertTrue(wrong.waitForExistence(timeout: 20))

        code.tap()
        code.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 8))
        code.typeText("246810")
        app.buttons["auth.enter"].tap()
        XCTAssertTrue(app.staticTexts["Você entrou"].waitForExistence(timeout: 20))
        attach("signed-in")

        app.terminate()
        app.launch()
        XCTAssertTrue(app.staticTexts["Você entrou"].waitForExistence(timeout: 20))

        signOut.tap()
        XCTAssertTrue(start.waitForExistence(timeout: 20))
        app.terminate()
        app.launch()
        XCTAssertTrue(start.waitForExistence(timeout: 20))
    }

    @MainActor
    private func attach(_ name: String) {
        let shot = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        shot.name = name
        shot.lifetime = .keepAlways
        add(shot)
    }
}
