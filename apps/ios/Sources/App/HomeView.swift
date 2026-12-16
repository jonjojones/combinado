import SwiftUI

struct HomeView: View {
    let title: String
    @State var model: HealthModel

    var body: some View {
        NavigationStack {
            List {
                Section {
                    Text(Copy.text(.tagline))
                }
                Section(Copy.text(.healthTitle)) {
                    status
                }
            }
            .navigationTitle(title)
            .refreshable { await model.refresh() }
            .task { await model.refresh() }
        }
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
