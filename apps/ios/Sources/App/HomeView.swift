import SwiftUI

struct HomeView: View {
    let title: String
    @State var model: HealthModel
    @State var auth: AuthModel
    @State var agreements: AgreementListModel
    @State private var router = Router()
    private let links = SharedLinks()

    var body: some View {
        NavigationStack(path: $router.path) {
            List {
                Section {
                    Text(Copy.text(.tagline))
                    if auth.account == .signedOut {
                        Text(Copy.text(.homeSignedOut)).foregroundStyle(.secondary)
                    }
                }
                if auth.account == .signedIn {
                    list
                }
                AccountSection(model: auth)
                if !model.state.isOK {
                    Section(Copy.text(.healthTitle)) {
                        status
                    }
                }
            }
            .navigationTitle(title)
            .refreshable { await refresh() }
            .task { await refresh() }
            .onChange(of: auth.account) { _, account in
                if account == .signedIn {
                    Task { await agreements.refresh() }
                } else if account == .signedOut {
                    agreements.forget()
                    router.path = []
                }
            }
            .onChange(of: router.path) { _, path in
                if path.isEmpty { Task { await agreements.refresh() } }
            }
            .sheet(isPresented: $auth.showingSignIn, onDismiss: auth.cancelSignIn) { SignInView(model: auth) }
            .navigationDestination(for: Route.self) { route in
                destination(route)
            }
        }
        .environment(router)
    }

    @ViewBuilder
    private var list: some View {
        Section(Copy.text(.homeTitle)) {
            NavigationLink(value: Route.newDraft) {
                Label(Copy.text(.homeNew), systemImage: "plus.circle.fill")
            }
            .accessibilityIdentifier("home.new")
            if let error = agreements.error {
                Label(Copy.text(error.copyKey), systemImage: "exclamationmark.triangle.fill")
            }
            if let items = agreements.items {
                if items.isEmpty {
                    Text(Copy.text(.homeEmpty)).foregroundStyle(.secondary)
                }
                ForEach(items, id: \.id) { item in
                    NavigationLink(value: Route.agreement(item.id)) { AgreementRow(item: item) }
                }
            } else if agreements.loading {
                ProgressView()
            }
        }
    }

    @ViewBuilder
    private func destination(_ route: Route) -> some View {
        let service = agreements.service
        switch route {
        case .agreement(let id):
            AgreementView(model: AgreementModel(id: id, service: service), links: links)
        case .newDraft:
            TermsEditorView(mode: .new, service: service)
        case .edit(let id):
            TermsEditorView(mode: .edit(id), service: service)
        case .review(let id):
            ReviewView(model: AgreementModel(id: id, service: service), links: links)
        }
    }

    private func refresh() async {
        async let health: Void = model.refresh()
        async let account: Void = auth.refresh()
        _ = await (health, account)
        if auth.account == .signedIn { await agreements.refresh() }
    }

    @ViewBuilder
    private var status: some View {
        switch model.state {
        case .loading:
            HStack(spacing: 12) {
                ProgressView()
                Text(Copy.text(.healthLoading))
            }
            .accessibilityElement(children: .combine)
        case .ok(let version):
            Label(Copy.text(.healthOK), systemImage: "checkmark.circle.fill")
            Text(Copy.text(.healthVersion, ["version": version]))
                .foregroundStyle(.secondary)
        case .degraded(let version):
            Label(Copy.text(.healthDegraded), systemImage: "exclamationmark.triangle.fill")
            Text(Copy.text(.healthVersion, ["version": version]))
                .foregroundStyle(.secondary)
            retry
        case .unreachable:
            Label(Copy.text(.healthUnreachable), systemImage: "wifi.slash")
            retry
        }
    }

    private var retry: some View {
        Button(Copy.text(.healthRetry)) {
            Task { await model.refresh() }
        }
    }
}
