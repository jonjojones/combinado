import Foundation

extension Terms {
    static let empty = Terms(
        creatorName: "", inviteeName: "", what: "", doneWhen: "", due: "", dueDate: "", amountCents: 0, currency: ""
    )

    func name(of role: Role) -> String { role == .creator ? creatorName : inviteeName }
    func otherName(for role: Role) -> String { role == .creator ? inviteeName : creatorName }
}

enum Money {
    /// Reads a Brazilian amount such as "1.500,50", "150" or "R$ 99,9" into centavos.
    /// An empty value is no amount; anything unreadable is nil, never a guess.
    static func cents(from raw: String) -> Int64? {
        let text = raw.replacingOccurrences(of: "R$", with: "").filter { !$0.isWhitespace }
        if text.isEmpty { return 0 }
        guard let match = text.wholeMatch(of: /(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d{1,2}))?/) else { return nil }
        let whole = match.1.replacingOccurrences(of: ".", with: "")
        let fraction = String(match.2 ?? "0").padding(toLength: 2, withPad: "0", startingAt: 0)
        guard whole.count <= 12, let units = Int64(whole), let part = Int64(fraction) else { return nil }
        let cents = units * 100 + part
        return cents <= 100_000_000_000 ? cents : nil
    }

    static func text(_ cents: Int64) -> String {
        (Decimal(cents) / 100).formatted(.currency(code: "BRL").locale(Locale(identifier: "pt_BR")))
    }

    /// For the amount field: "1500,50", without a currency sign.
    static func field(_ cents: Int64) -> String {
        guard cents != 0 else { return "" }
        return (Decimal(cents) / 100).formatted(
            .number.precision(.fractionLength(2)).grouping(.never).locale(Locale(identifier: "pt_BR"))
        )
    }
}

enum CalendarDate {
    private static let calendar: Calendar = {
        var c = Calendar(identifier: .gregorian)
        c.timeZone = TimeZone(identifier: "UTC")!
        return c
    }()

    /// A calendar date, never shifted by a time zone.
    static func text(_ ymd: String) -> String {
        let parts = ymd.split(separator: "-")
        guard parts.count == 3 else { return ymd }
        return "\(parts[2])/\(parts[1])/\(parts[0])"
    }

    static func date(_ ymd: String) -> Date? {
        let parts = ymd.split(separator: "-").compactMap { Int($0) }
        guard parts.count == 3 else { return nil }
        return calendar.date(from: DateComponents(year: parts[0], month: parts[1], day: parts[2]))
    }

    static func ymd(_ date: Date) -> String {
        let c = calendar.dateComponents([.year, .month, .day], from: date)
        return String(format: "%04d-%02d-%02d", c.year ?? 0, c.month ?? 0, c.day ?? 0)
    }

    static func moment(_ date: Date) -> String {
        date.formatted(Date.FormatStyle(date: .numeric, time: .shortened, locale: Locale(identifier: "pt_BR"),
                                        timeZone: TimeZone(identifier: "America/Sao_Paulo")!))
    }

    static func day(_ date: Date) -> String {
        date.formatted(Date.FormatStyle(date: .numeric, time: .omitted, locale: Locale(identifier: "pt_BR"),
                                        timeZone: TimeZone(identifier: "America/Sao_Paulo")!))
    }
}

enum DisplayStatus: String, Sendable {
    case draft, awaitingYou = "awaiting_you", awaitingOther = "awaiting_other", active, changed, declined, withdrawn, expired

    init(state: Components.Schemas.AgreementState, changePending: Bool, needsResponse: Bool) {
        switch state {
        case .draft: self = .draft
        case .awaitingAcceptance: self = needsResponse ? .awaitingYou : .awaitingOther
        case .active: self = changePending ? .changed : .active
        case .declined: self = .declined
        case .withdrawn: self = .withdrawn
        case .expired: self = .expired
        }
    }

    var copyKey: Copy.Key { Copy.Key(rawValue: "status.\(rawValue)") ?? .statusDraft }
}

extension Agreement {
    var needsResponse: Bool { versions.contains { $0.state == .sent && !$0.acceptedBy.contains(role) } }
    var myDraft: Version? { versions.first { $0.state == .draft && $0.author == role } }
    var offer: Version? { versions.first { $0.state == .sent } }
    var current: Version? { versions.first { $0.state == .active } }
    var closed: Bool { [.declined, .withdrawn, .expired].contains(state) }
    var everSent: Bool { versions.contains { $0.number > 0 } }
    var status: DisplayStatus { DisplayStatus(state: state, changePending: changePending, needsResponse: needsResponse) }

    /// The terms both people last saw together: the open offer, else the active or latest version.
    var shown: Version? {
        offer ?? current ?? versions.filter { $0.number > 0 }.max { $0.number < $1.number }
    }

    var title: String {
        let terms = shown?.terms ?? myDraft?.terms
        let line = terms?.what.split(separator: "\n").first.map(String.init) ?? ""
        return line.isEmpty ? Copy.text(.listUntitled) : String(line.prefix(80))
    }
}

extension AgreementSummary {
    var status: DisplayStatus { DisplayStatus(state: state, changePending: changePending, needsResponse: needsResponse) }
}

struct TermsChange: Equatable, Identifiable {
    let label: Copy.Key
    let before: String
    let after: String
    var id: String { label.rawValue }
}

/// Every changed field, before and after, so no change is hidden.
func changes(from before: Terms, to after: Terms, role: Role) -> [TermsChange] {
    func due(_ t: Terms) -> String { t.due == "date" ? CalendarDate.text(t.dueDate) : t.due == "no_date" ? "—" : "" }
    func amount(_ t: Terms) -> String { t.amountCents == 0 ? "—" : Money.text(t.amountCents) }
    let mine: Copy.Key = .termsYourName, theirs: Copy.Key = .termsOtherName
    let rows: [(Copy.Key, String, String)] = [
        (role == .creator ? mine : theirs, before.creatorName, after.creatorName),
        (role == .creator ? theirs : mine, before.inviteeName, after.inviteeName),
        (.termsWhat, before.what, after.what),
        (.termsDoneWhen, before.doneWhen, after.doneWhen),
        (.termsDue, due(before), due(after)),
        (.termsAmount, amount(before), amount(after)),
    ]
    return rows.filter { $0.1 != $0.2 }.map { TermsChange(label: $0.0, before: $0.1, after: $0.2) }
}

extension AgreementError {
    var copyKey: Copy.Key {
        switch self {
        case .unauthenticated: .errorUnauthenticated
        case .notFound: .errorNotFound
        case .conflict: .errorConflict
        case .closed: .errorClosed
        case .noChange: .errorNoChange
        case .invitationRefused: .errorInvitationRefused
        case .invitationClosed: .errorInvitationClosed
        case .inviteeEmailRequired: .errorInviteeEmailRequired
        case .invalidEmail: .errorInvalidEmail
        case .adultRequired: .errorAdultRequired
        case .methodRequired: .errorMethodRequired
        case .tooManyRequests: .errorTooManyRequests
        case .unavailable: .errorUnavailable
        case .invalidTerms: .errorInvalidTerms
        case .connection: .errorGeneric
        case .storage: .authErrorStorage
        }
    }
}
