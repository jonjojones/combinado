import Foundation
import Observation

enum Route: Hashable {
    case agreement(String)
    case newDraft
    case edit(String)
    case review(String)
}

@MainActor
@Observable
final class Router {
    var path: [Route] = []

    /// Replaces the current screen, so Back skips a finished step.
    func replaceTop(with route: Route) {
        if !path.isEmpty { path.removeLast() }
        path.append(route)
    }
}

@MainActor
@Observable
final class AgreementListModel {
    private(set) var items: [AgreementSummary]?
    private(set) var error: AgreementError?
    private(set) var loading = false
    let service: any AgreementsServicing

    init(service: any AgreementsServicing) { self.service = service }

    func refresh() async {
        loading = true
        defer { loading = false }
        do {
            items = try await service.list()
            error = nil
        } catch {
            self.error = error
        }
    }

    func forget() {
        items = nil
        error = nil
    }
}

/// One agreement on screen. Every action answers with the agreement as the server now has it.
@MainActor
@Observable
final class AgreementModel {
    let id: String
    private(set) var agreement: Agreement?
    private(set) var error: AgreementError?
    private(set) var busy = false
    /// A new share link. Shown once, kept only in memory.
    var shareLink: URL?
    var notice: Copy.Key?
    private let service: any AgreementsServicing

    init(id: String, service: any AgreementsServicing) {
        self.id = id
        self.service = service
    }

    func load() async {
        await perform { try await self.service.get(self.id) }
    }

    func accept(_ version: String, adult: Bool, method: Bool) async {
        await perform { try await self.service.accept(self.id, version: version, adult: adult, method: method) }
    }

    func decline(_ version: String) async {
        await perform { try await self.service.decline(self.id, version: version) }
    }

    func withdraw(_ version: String) async {
        await perform { try await self.service.withdraw(self.id, version: version) }
    }

    func startChange() async -> Bool {
        await perform { try await self.service.startDraft(self.id) }
    }

    func send(_ version: String, adult: Bool, method: Bool, inviteeEmail: String?) async -> Bool {
        let email = inviteeEmail?.trimmingCharacters(in: .whitespaces)
        return await perform {
            let sent = try await self.service.send(
                self.id, version: version, adult: adult, method: method, inviteeEmail: email?.isEmpty == false ? email : nil)
            self.shareLink = sent.link
            return sent.agreement
        }
    }

    func renewLink() async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            shareLink = try await service.renewLink(id)
            error = nil
        } catch {
            self.error = error
        }
    }

    func block(_ on: Bool) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            try await service.block(id, on: on)
            agreement = try await service.get(id)
            error = nil
        } catch {
            self.error = error
        }
    }

    func report(_ reason: ReportReason) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            try await service.report(id, reason: reason)
            notice = .reportDone
            error = nil
        } catch {
            self.error = error
        }
    }

    @discardableResult
    private func perform(_ work: () async throws -> Agreement) async -> Bool {
        guard !busy else { return false }
        busy = true
        defer { busy = false }
        do {
            agreement = try await work()
            error = nil
            return true
        } catch {
            self.error = error as? AgreementError ?? .connection
            return false
        }
    }
}
