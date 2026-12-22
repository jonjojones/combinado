import SwiftUI

struct StatusBadge: View {
    let status: DisplayStatus

    var body: some View {
        let strong = status == .awaitingYou || status == .changed
        Text(Copy.text(status.copyKey))
            .font(.footnote.weight(.semibold))
            .padding(.horizontal, 10)
            .padding(.vertical, 3)
            .foregroundStyle(strong ? Color.white : Color.accentColor)
            .background(Capsule().fill(strong ? Color.accentColor : Color.clear))
            .overlay(Capsule().stroke(Color.accentColor))
            .accessibilityIdentifier("agreement.status")
    }
}

struct AgreementRow: View {
    let item: AgreementSummary

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(item.title.isEmpty ? Copy.text(.listUntitled) : item.title)
                .font(.headline)
            if !item.otherName.isEmpty {
                Text(Copy.text(.listWith, ["name": item.otherName]))
                    .foregroundStyle(.secondary)
            }
            HStack {
                StatusBadge(status: item.status)
                Spacer()
                Text(Copy.text(.listUpdated, ["date": CalendarDate.day(item.updatedAt)]))
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
        }
        .padding(.vertical, 4)
        .accessibilityElement(children: .combine)
    }
}

/// The terms in plain language: the same words both people review.
struct TermsSummary: View {
    let terms: Terms

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(Copy.text(.reviewParties, ["creator": or(terms.creatorName), "invitee": or(terms.inviteeName)]))
            Text(or(terms.what))
                .padding(.leading, 12)
                .overlay(alignment: .leading) { Rectangle().fill(Color.accentColor).frame(width: 3) }
            Text(terms.due == "date"
                 ? Copy.text(.reviewDueDate, ["date": CalendarDate.text(terms.dueDate)])
                 : Copy.text(.reviewDueNone))
            if terms.amountCents > 0 {
                Text(Copy.text(.reviewAmount, ["amount": Money.text(terms.amountCents)]))
            }
            if !terms.doneWhen.isEmpty {
                Text(Copy.text(.reviewDoneWhen, ["text": terms.doneWhen]))
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("agreement.summary")
    }

    private func or(_ s: String) -> String { s.isEmpty ? "—" : s }
}

struct ChangesView: View {
    let before: Terms
    let after: Terms
    let role: Role

    var body: some View {
        let list = changes(from: before, to: after, role: role)
        if list.isEmpty {
            Text(Copy.text(.changeNone))
        } else {
            ForEach(list) { change in
                VStack(alignment: .leading, spacing: 4) {
                    Text(Copy.text(change.label)).font(.subheadline.weight(.semibold))
                    Text("\(Copy.text(.changeBefore)): \(change.before.isEmpty ? "—" : change.before)")
                        .strikethrough()
                        .foregroundStyle(.secondary)
                    Text("\(Copy.text(.changeAfter)): \(change.after.isEmpty ? "—" : change.after)")
                        .fontWeight(.semibold)
                }
                .accessibilityElement(children: .combine)
            }
        }
    }
}

/// The two affirmations a person makes when accepting. Their texts are versioned by the API.
struct Affirmations: View {
    @Binding var adult: Bool
    @Binding var method: Bool

    var body: some View {
        Toggle(Copy.text(.acceptAdult), isOn: $adult).accessibilityIdentifier("accept.adult")
        Toggle(Copy.text(.acceptMethod), isOn: $method).accessibilityIdentifier("accept.method")
    }
}

struct ProblemLabel: View {
    let error: AgreementError?

    var body: some View {
        if let error {
            Label(Copy.text(error.copyKey), systemImage: "exclamationmark.circle.fill")
                .fontWeight(.semibold)
                .accessibilityIdentifier("agreement.error")
                .onAppear { AccessibilityNotification.Announcement(Copy.text(error.copyKey)).post() }
        }
    }
}

// MARK: - Editing

struct TermsEditorView: View {
    enum Mode: Hashable { case new, edit(String) }

    let mode: Mode
    let service: any AgreementsServicing
    @Environment(Router.self) private var router

    @State private var loaded = false
    @State private var role: Role = .creator
    @State private var versionID = ""
    @State private var isChange = false
    @State private var mine = ""
    @State private var theirs = ""
    @State private var what = ""
    @State private var doneWhen = ""
    @State private var due = ""
    @State private var dueDate = Date()
    @State private var amount = ""
    @State private var busy = false
    @State private var error: AgreementError?
    @State private var amountInvalid = false

    var body: some View {
        Form {
            if isChange {
                Section { Text(Copy.text(.changeExplain)) }
            }
            Section {
                ProblemLabel(error: error)
                TextField(Copy.text(.termsYourName), text: $mine)
                    .textContentType(.name)
                    .accessibilityIdentifier("terms.yourName")
                problem("creator_name", "invitee_name", mineIsCreator: true)
                TextField(Copy.text(.termsOtherName), text: $theirs)
                    .accessibilityIdentifier("terms.otherName")
                problem("creator_name", "invitee_name", mineIsCreator: false)
            }
            Section {
                TextField(Copy.text(.termsWhat), text: $what, axis: .vertical)
                    .lineLimit(3...8)
                    .accessibilityIdentifier("terms.what")
                problem("what")
            } header: {
                Text(Copy.text(.termsWhat))
            } footer: {
                Text(Copy.text(.termsWhatHint))
            }
            Section {
                TextField(Copy.text(.termsDoneWhen), text: $doneWhen, axis: .vertical)
                    .lineLimit(2...4)
                    .accessibilityIdentifier("terms.doneWhen")
                problem("done_when")
            } header: {
                Text(Copy.text(.termsDoneWhen))
            } footer: {
                Text(Copy.text(.termsDoneWhenHint))
            }
            Section(Copy.text(.termsDue)) {
                Picker(Copy.text(.termsDue), selection: $due) {
                    Text(Copy.text(.termsDueDate)).tag("date")
                    Text(Copy.text(.termsDueNone)).tag("no_date")
                }
                .pickerStyle(.inline)
                .labelsHidden()
                .accessibilityIdentifier("terms.due")
                if due == "date" {
                    DatePicker(Copy.text(.termsDueDateLabel), selection: $dueDate, displayedComponents: .date)
                }
                problem("due", "due_date")
            }
            Section {
                TextField("0,00", text: $amount)
                    .keyboardType(.decimalPad)
                    .accessibilityIdentifier("terms.amount")
                if amountInvalid {
                    Text(Copy.text(.termsErrorAmount)).fontWeight(.semibold)
                }
            } header: {
                Text(Copy.text(.termsAmount))
            } footer: {
                Text(Copy.text(.termsAmountHint))
            }
            Section {
                Button(Copy.text(.termsReview)) { Task { await save(review: true) } }
                    .accessibilityIdentifier("terms.review")
                Button(Copy.text(.termsSave)) { Task { await save(review: false) } }
                    .accessibilityIdentifier("terms.save")
            } footer: {
                Text(Copy.text(.termsPrivate))
            }
            .disabled(busy || !loaded)
        }
        .navigationTitle(Copy.text(mode == .new ? .termsNewTitle : isChange ? .termsChangeTitle : .termsEditTitle))
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    @ViewBuilder
    private func problem(_ fields: String..., mineIsCreator: Bool? = nil) -> some View {
        if case .invalidTerms(let problems) = error {
            let relevant = problems.filter { p in
                guard fields.contains(p.field) else { return false }
                guard let mineIsCreator else { return true }
                let creatorField = p.field == "creator_name"
                return (role == .creator) == (creatorField == mineIsCreator)
            }
            ForEach(relevant, id: \.field) { p in
                Text(Copy.text(Copy.Key(rawValue: "terms.error.\(p.problem.rawValue)") ?? .termsErrorInvalid))
                    .fontWeight(.semibold)
            }
        }
    }

    private func load() async {
        guard !loaded else { return }
        guard case .edit(let id) = mode else {
            loaded = true
            return
        }
        do throws(AgreementError) {
            let a = try await service.get(id)
            guard let draft = a.myDraft, let t = draft.terms else { throw .conflict }
            fill(a.role, draft, t)
            loaded = true
        } catch {
            self.error = error
        }
    }

    private func fill(_ role: Role, _ draft: Version, _ t: Terms) {
        self.role = role
        versionID = draft.id
        isChange = draft.baseId != nil
        mine = t.name(of: role)
        theirs = t.otherName(for: role)
        what = t.what
        doneWhen = t.doneWhen
        due = t.due
        if let date = CalendarDate.date(t.dueDate) { dueDate = date }
        amount = Money.field(t.amountCents)
    }

    private var terms: Terms? {
        guard let cents = Money.cents(from: amount) else { return nil }
        return Terms(
            creatorName: role == .creator ? mine : theirs,
            inviteeName: role == .creator ? theirs : mine,
            what: what,
            doneWhen: doneWhen,
            due: due,
            dueDate: due == "date" ? CalendarDate.ymd(dueDate) : "",
            amountCents: cents,
            currency: cents > 0 ? "BRL" : ""
        )
    }

    private func save(review: Bool) async {
        guard let terms else {
            amountInvalid = true
            return
        }
        amountInvalid = false
        busy = true
        defer { busy = false }
        do {
            let id: String
            switch mode {
            case .new:
                id = try await service.create(terms).id
            case .edit(let existing):
                id = try await service.edit(existing, version: versionID, terms: terms).id
            }
            error = nil
            if review {
                router.replaceTop(with: .review(id))
            } else if mode == .new {
                router.replaceTop(with: .agreement(id))
            } else {
                router.path.removeLast()
            }
        } catch {
            self.error = error
        }
    }
}

// MARK: - Review and send

struct ReviewView: View {
    @State var model: AgreementModel
    let links: SharedLinks
    @Environment(Router.self) private var router
    @State private var email = ""
    @State private var adult = false
    @State private var method = false

    var body: some View {
        Form {
            if let a = model.agreement, let draft = a.myDraft, let terms = draft.terms {
                Section {
                    ProblemLabel(error: model.error)
                    if case .invalidTerms(let problems) = model.error {
                        ForEach(problems, id: \.field) { p in
                            Text("\(Copy.text(fieldLabel(p.field, role: a.role))): \(Copy.text(Copy.Key(rawValue: "terms.error.\(p.problem.rawValue)") ?? .termsErrorInvalid))")
                        }
                    }
                }
                Section(Copy.text(.detailTerms)) { TermsSummary(terms: terms) }
                if let baseID = draft.baseId, let base = a.versions.first(where: { $0.id == baseID })?.terms {
                    Section(Copy.text(.changeTitle)) { ChangesView(before: base, after: terms, role: a.role) }
                }
                if a.role == .creator && !a.inviteeJoined {
                    Section {
                        TextField(Copy.text(.authEmailLabel), text: $email)
                            .textContentType(.emailAddress)
                            .keyboardType(.emailAddress)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                            .accessibilityIdentifier("review.email")
                    } header: {
                        Text(Copy.text(.reviewInviteeEmail, ["name": terms.otherName(for: a.role).isEmpty ? "—" : terms.otherName(for: a.role)]))
                    } footer: {
                        Text(Copy.text(a.everSent ? .reviewInviteeEmailKept : .reviewInviteeEmailHint))
                    }
                }
                Section {
                    Affirmations(adult: $adult, method: $method)
                } footer: {
                    Text(Copy.text(.reviewBinding))
                }
                Section {
                    Button(Copy.text(.reviewSend)) {
                        Task {
                            if await model.send(draft.id, adult: adult, method: method, inviteeEmail: email) {
                                if let link = model.shareLink { links.put(link, for: model.id) }
                                router.replaceTop(with: .agreement(model.id))
                            }
                        }
                    }
                    .disabled(model.busy || !adult || !method)
                    .accessibilityIdentifier("review.send")
                    Button(Copy.text(.reviewEdit)) { router.replaceTop(with: .edit(model.id)) }
                }
            } else if model.agreement == nil {
                ProblemLabel(error: model.error)
                ProgressView()
            }
        }
        .navigationTitle(Copy.text(.reviewTitle))
        .navigationBarTitleDisplayMode(.inline)
        .task { await model.load() }
    }
}

func fieldLabel(_ field: String, role: Role) -> Copy.Key {
    switch field {
    case "creator_name": role == .creator ? .termsYourName : .termsOtherName
    case "invitee_name": role == .creator ? .termsOtherName : .termsYourName
    case "what": .termsWhat
    case "done_when": .termsDoneWhen
    case "due", "due_date": .termsDue
    default: .termsAmount
    }
}

// MARK: - One agreement

struct AgreementView: View {
    @State var model: AgreementModel
    let links: SharedLinks
    @Environment(Router.self) private var router
    @State private var adult = false
    @State private var method = false
    @State private var confirmDecline = false
    @State private var choosingReason = false

    var body: some View {
        List {
            if let a = model.agreement {
                content(a)
            } else {
                ProblemLabel(error: model.error)
                ProgressView()
            }
        }
        .navigationTitle(model.agreement?.title ?? "")
        .navigationBarTitleDisplayMode(.inline)
        .refreshable { await model.load() }
        .task {
            if let link = links.take(for: model.id) { model.shareLink = link }
            await model.load()
        }
        .sheet(item: Binding(get: { model.shareLink.map(ShareItem.init) }, set: { model.shareLink = $0?.url })) { item in
            ShareLinkSheet(url: item.url, name: model.agreement?.shown?.terms?.otherName(for: .creator) ?? "",
                           expires: model.agreement?.offer?.expiresAt)
        }
    }

    @ViewBuilder
    private func content(_ a: Agreement) -> some View {
        let other = (a.shown?.terms ?? a.myDraft?.terms)?.otherName(for: a.role) ?? ""
        let who = { (role: Role) in role == a.role ? Copy.text(.detailYou) : (other.isEmpty ? "—" : other) }
        Section {
            StatusBadge(status: a.status)
            ProblemLabel(error: model.error)
            if let notice = model.notice {
                Text(Copy.text(notice)).accessibilityIdentifier("agreement.notice")
            }
        }

        if a.state == .draft, let draft = a.myDraft, let terms = draft.terms {
            Section {
                TermsSummary(terms: terms)
                NavigationLink(Copy.text(.termsReview), value: Route.review(a.id))
                    .accessibilityIdentifier("agreement.review")
                NavigationLink(Copy.text(.termsEditTitle), value: Route.edit(a.id))
            } header: {
                Text(Copy.text(.detailDraft))
            } footer: {
                Text(Copy.text(.termsPrivate))
            }
        }

        if let open = a.offer, let terms = open.terms {
            Section {
                if let current = a.current?.terms, open.baseId == a.current?.id {
                    ChangesView(before: current, after: terms, role: a.role)
                    Text(Copy.text(.changeExplain)).foregroundStyle(.secondary)
                } else {
                    TermsSummary(terms: terms)
                }
                accepted(open, who)
                if a.needsResponse {
                    Affirmations(adult: $adult, method: $method)
                    Button(Copy.text(.acceptSubmit)) {
                        Task { await model.accept(open.id, adult: adult, method: method) }
                    }
                    .disabled(model.busy || !adult || !method)
                    .accessibilityIdentifier("agreement.accept")
                    Button(Copy.text(.declineSubmit), role: .destructive) { confirmDecline = true }
                        .disabled(model.busy)
                        .accessibilityIdentifier("agreement.decline")
                        .confirmationDialog(Copy.text(.declineBody), isPresented: $confirmDecline, titleVisibility: .visible) {
                            Button(Copy.text(.declineSubmit), role: .destructive) {
                                Task { await model.decline(open.id) }
                            }
                        }
                } else {
                    if let expires = open.expiresAt {
                        Text(Copy.text(.detailWaiting, ["name": who(a.role == .creator ? .invitee : .creator), "date": CalendarDate.day(expires)]))
                    }
                    if open.author == a.role {
                        if a.role == .creator && !a.inviteeJoined {
                            Button(Copy.text(.inviteRenew)) { Task { await model.renewLink() } }
                                .disabled(model.busy)
                        }
                        Button(Copy.text(.withdrawSubmit), role: .destructive) { Task { await model.withdraw(open.id) } }
                            .disabled(model.busy)
                    }
                }
            } header: {
                Text("\(Copy.text(.detailOffer)) · \(Copy.text(.detailVersion, ["number": String(open.number)]))")
            }
        }

        if let current = a.current, let terms = current.terms {
            Section(Copy.text(.detailCurrent) + " · " + Copy.text(.detailVersion, ["number": String(current.number)])) {
                TermsSummary(terms: terms)
                accepted(current, who)
            }
        }

        if !a.closed && a.state != .draft {
            Section {
                if a.myDraft != nil {
                    NavigationLink(Copy.text(.changeContinue), value: Route.edit(a.id))
                } else {
                    Button(Copy.text(.changeStart)) {
                        Task { if await model.startChange() { router.path.append(.edit(a.id)) } }
                    }
                    .disabled(model.busy)
                    .accessibilityIdentifier("agreement.change")
                }
            } footer: {
                Text(Copy.text(.changeExplain))
            }
        }

        if a.closed {
            Section {
                Text(Copy.text(.detailClosed))
                if let terms = a.shown?.terms { TermsSummary(terms: terms) } else { Text(Copy.text(.detailUnavailable)) }
            }
        }

        if !a.events.isEmpty {
            Section(Copy.text(.detailHistory)) {
                ForEach(a.events.reversed(), id: \.seq) { e in
                    let number = a.versions.first { $0.id == e.versionId }.map { String($0.number) } ?? ""
                    let actor = e.actor.map(who).map { $0.prefix(1).uppercased() + $0.dropFirst() } ?? ""
                    VStack(alignment: .leading) {
                        Text(Copy.text(Copy.Key(rawValue: "event.\(e._type.rawValue)") ?? .eventOther, ["actor": actor, "number": number]))
                        Text(CalendarDate.moment(e.at)).font(.caption).foregroundStyle(.secondary)
                    }
                    .accessibilityElement(children: .combine)
                }
            }
        }

        Section(Copy.text(.safetyTitle)) {
            if a.role == .invitee {
                if a.blocked {
                    Text(Copy.text(.blockDone))
                    Button(Copy.text(.unblockSubmit)) { Task { await model.block(false) } }.disabled(model.busy)
                } else {
                    Button(Copy.text(.blockSubmit), role: .destructive) { Task { await model.block(true) } }
                        .disabled(model.busy)
                        .accessibilityIdentifier("agreement.block")
                    Text(Copy.text(.blockBody)).font(.footnote).foregroundStyle(.secondary)
                }
            }
            Button(Copy.text(.reportTitle)) { choosingReason = true }
                .disabled(model.busy)
                .accessibilityIdentifier("agreement.report")
                .confirmationDialog(Copy.text(.reportBody), isPresented: $choosingReason, titleVisibility: .visible) {
                    ForEach(ReportReason.allCases, id: \.self) { reason in
                        Button(Copy.text(Copy.Key(rawValue: "report.reason.\(reason.rawValue)") ?? .reportReasonOther)) {
                            Task { await model.report(reason) }
                        }
                    }
                }
        }
    }

    @ViewBuilder
    private func accepted(_ v: Version, _ who: (Role) -> String) -> some View {
        if !v.acceptedBy.isEmpty {
            Text(Copy.text(.detailAccepted, ["names": v.acceptedBy.map(who).joined(separator: ", ")]))
                .font(.footnote)
                .foregroundStyle(.secondary)
        }
    }
}

private struct ShareItem: Identifiable {
    let url: URL
    var id: String { url.absoluteString }
}

struct ShareLinkSheet: View {
    let url: URL
    let name: String
    let expires: Date?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    Text(Copy.text(.inviteBody, ["name": name.isEmpty ? "—" : name,
                                                 "date": expires.map(CalendarDate.day) ?? "—"]))
                    ShareLink(item: url) { Label(Copy.text(.inviteShare), systemImage: "square.and.arrow.up") }
                        .accessibilityIdentifier("invite.share")
                    Button(Copy.text(.inviteCopy)) { UIPasteboard.general.url = url }
                }
            }
            .navigationTitle(Copy.text(.inviteTitle))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) { Button(Copy.text(.inviteDone)) { dismiss() } }
            }
        }
    }
}

/// Hands a new share link from the screen that sent the agreement to the agreement screen.
/// Memory only: a link is never written to disk.
@MainActor
final class SharedLinks {
    private var links: [String: URL] = [:]
    func put(_ url: URL, for id: String) { links[id] = url }
    func take(for id: String) -> URL? { links.removeValue(forKey: id) }
}
