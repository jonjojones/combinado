import XCTest

/// Needs the local API with test sign-in: make db migrate api-dev
/// The app is Ana, who creates and sends. Bruno answers through the API, as from a browser.
final class LiveAgreementTests: XCTestCase {
    private let api = URL(string: "http://127.0.0.1:18080")!

    @MainActor
    func testCreateSendAndSeeTheAnswer() async throws {
        continueAfterFailure = false
        let app = XCUIApplication()
        app.launch()
        let id = UUID().uuidString.lowercased()
        signIn(app, email: "ana-ios-\(id)@example.com")

        let new = app.buttons["home.new"]
        XCTAssertTrue(new.waitForExistence(timeout: 20))
        new.tap()
        type(app, "terms.yourName", "Ana")
        type(app, "terms.otherName", "Bruno")
        type(app, "terms.what", "Bruno rega as plantas da Ana durante a viagem.")
        type(app, "terms.doneWhen", "As plantas estão vivas na volta.")
        app.buttons["Sem data por enquanto"].tap()
        attach("draft")
        reveal(app, app.buttons["terms.review"]).tap()

        let email = app.textFields["review.email"]
        XCTAssertTrue(email.waitForExistence(timeout: 20))
        XCTAssertTrue(app.staticTexts["Ana e Bruno combinam:"].exists)
        email.tap()
        let bruno = "bruno-ios-\(id)@example.com"
        email.typeText(bruno)
        toggle(reveal(app, app.switches["accept.adult"]))
        toggle(reveal(app, app.switches["accept.method"]))
        attach("review")
        reveal(app, app.buttons["review.send"]).tap()

        XCTAssertTrue(app.buttons["invite.share"].waitForExistence(timeout: 20))
        attach("share")
        app.buttons["Ver combinado"].tap()
        XCTAssertTrue(app.staticTexts["Aguardando a outra pessoa"].waitForExistence(timeout: 20))

        // Bruno proves his email and accepts version 1 through the API.
        let token = try await apiSignIn(bruno)
        let list = try await call("GET", "/v1/agreements", token: token)
        let items = try XCTUnwrap(list["items"] as? [[String: Any]])
        let agreementID = try XCTUnwrap(items.first?["id"] as? String)
        let agreement = try await call("GET", "/v1/agreements/\(agreementID)", token: token)
        let versions = try XCTUnwrap(agreement["versions"] as? [[String: Any]])
        let version = try XCTUnwrap(versions.first?["id"] as? String)
        _ = try await call("POST", "/v1/agreements/\(agreementID)/versions/\(version)/accept",
                           body: ["adult_affirmed": true, "method_affirmed": true], token: token)

        let active = app.staticTexts["Combinado ativo"]
        for _ in 0..<4 where !active.exists { // pull to refresh, from the top of the list
            let top = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.25))
            top.press(forDuration: 0.1, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.85)))
            _ = active.waitForExistence(timeout: 5)
        }
        XCTAssertTrue(active.exists)
        attach("active")
    }

    @MainActor
    private func signIn(_ app: XCUIApplication, email: String) {
        let signOut = app.buttons["auth.signOut"]
        if signOut.waitForExistence(timeout: 5) { signOut.tap() }
        let start = app.buttons["auth.start"]
        XCTAssertTrue(start.waitForExistence(timeout: 20))
        start.tap()
        type(app, "auth.email", email)
        app.buttons["auth.send"].tap()
        let code = app.textFields["auth.code"]
        XCTAssertTrue(code.waitForExistence(timeout: 20))
        code.tap()
        code.typeText("246810")
        app.buttons["auth.enter"].tap()
        XCTAssertTrue(app.staticTexts["Você entrou"].waitForExistence(timeout: 20))
    }

    @MainActor
    private func type(_ app: XCUIApplication, _ id: String, _ text: String) {
        let field = app.textFields[id].exists ? app.textFields[id] : app.textViews[id]
        XCTAssertTrue(field.waitForExistence(timeout: 10), id)
        field.tap()
        field.typeText(text)
    }

    /// Forms are lazy: a row below the fold does not exist until it is scrolled to.
    @MainActor
    private func reveal(_ app: XCUIApplication, _ element: XCUIElement) -> XCUIElement {
        for _ in 0..<8 where !(element.exists && element.isHittable) {
            app.swipeUp(velocity: .slow)
        }
        XCTAssertTrue(element.exists)
        return element
    }

    @MainActor
    private func toggle(_ element: XCUIElement) {
        XCTAssertTrue(element.waitForExistence(timeout: 10))
        // On recent iOS the row holds the real switch as a child.
        let inner = element.switches.firstMatch
        (inner.exists ? inner : element).tap()
        XCTAssertEqual(element.value as? String, "1")
    }

    @MainActor
    private func apiSignIn(_ email: String) async throws -> String {
        let challenge = try await call("POST", "/v1/auth/email/challenges", body: ["email": email])
        let created = try await call("POST", "/v1/auth/email/sessions",
                                     body: ["challenge_id": challenge["challenge_id"] as Any, "code": "246810"])
        return try XCTUnwrap(created["token"] as? String)
    }

    @MainActor
    private func call(_ method: String, _ path: String, body: [String: Any]? = nil, token: String? = nil) async throws -> [String: Any] {
        var request = URLRequest(url: api.appending(path: path))
        request.httpMethod = method
        if let body {
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = try JSONSerialization.data(withJSONObject: body)
        }
        if let token { request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization") }
        let (data, response) = try await URLSession.shared.data(for: request)
        let status = (response as? HTTPURLResponse)?.statusCode ?? 0
        XCTAssertTrue((200..<300).contains(status), "\(method) \(path): \(status)")
        return (try? JSONSerialization.jsonObject(with: data) as? [String: Any]) ?? [:]
    }

    @MainActor
    private func attach(_ name: String) {
        let shot = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        shot.name = name
        shot.lifetime = .keepAlways
        add(shot)
    }
}
