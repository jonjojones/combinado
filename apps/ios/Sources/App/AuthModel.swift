import Foundation
import Observation

@MainActor
@Observable
final class AuthModel {
    enum Account: Equatable { case loading, signedOut, signedIn, unknown }

    private(set) var account: Account = .loading
    private(set) var pending: PendingCode?
    private(set) var error: AuthError?
    private(set) var busy = false
    var showingSignIn = false

    private let service: any AuthServicing
    private let store: any SessionStoring
    /// A check that started before a sign-in or sign-out must not overwrite its result.
    private var generation = 0

    init(service: any AuthServicing, store: any SessionStoring) {
        self.service = service
        self.store = store
    }

    func refresh() async {
        generation += 1
        let mine = generation
        let token: String?
        do {
            token = try store.read()
        } catch {
            account = .unknown
            return
        }
        guard let token else {
            account = .signedOut
            return
        }
        let check = await service.check(token: token)
        guard mine == generation else { return }
        switch check {
        case .valid: account = .signedIn
        case .unknown: account = .unknown
        case .invalid:
            try? store.clear()
            account = .signedOut
        }
    }

    func beginSignIn() {
        pending = nil
        error = nil
        showingSignIn = true
    }

    func askForAnotherCode() {
        pending = nil
        error = nil
    }

    func sendCode(to email: String) async {
        guard !busy else { return }
        busy = true
        error = nil
        defer { busy = false }
        do {
            pending = try await service.start(email: email)
        } catch {
            self.error = error
        }
    }

    func enter(code: String) async {
        guard !busy, let pending else { return }
        busy = true
        error = nil
        defer { busy = false }

        let token: String
        do {
            token = try await service.finish(challengeID: pending.challengeID, code: code)
        } catch {
            self.error = error
            return
        }
        do {
            try store.save(token)
        } catch {
            await service.revoke(token: token)
            self.error = .storage
            return
        }
        generation += 1
        account = .signedIn
        self.pending = nil
        showingSignIn = false
    }

    func signOut() async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        generation += 1
        do {
            let token = try? store.read() // an unreadable token must still be forgettable
            try store.clear()
            account = .signedOut
            if let token { await service.revoke(token: token) }
        } catch {
            account = .unknown
        }
    }
}
