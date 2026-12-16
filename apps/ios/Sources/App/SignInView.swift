import SwiftUI

struct SignInView: View {
    @Bindable var model: AuthModel
    @State private var email = ""
    @State private var code = ""
    @FocusState private var focus: Field?

    private enum Field { case email, code }

    var body: some View {
        NavigationStack {
            Form {
                if let pending = model.pending {
                    codeStep(pending)
                } else {
                    emailStep
                }
            }
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(Copy.text(.authCancel)) { model.showingSignIn = false }
                }
            }
            .onChange(of: model.error) { _, error in
                if let error {
                    AccessibilityNotification.Announcement(Copy.text(error.copyKey)).post()
                }
            }
        }
    }

    @ViewBuilder
    private var emailStep: some View {
        Section {
            Text(Copy.text(.authEmailTitle))
                .font(.title2.bold())
                .accessibilityAddTraits(.isHeader)
            Text(Copy.text(.authEmailBody))
            problem
        }
        Section(Copy.text(.authEmailLabel)) {
            TextField(Copy.text(.authEmailLabel), text: $email)
                .textContentType(.emailAddress)
                .keyboardType(.emailAddress)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .focused($focus, equals: .email)
                .submitLabel(.send)
                .onSubmit(send)
                .accessibilityIdentifier("auth.email")
                .onAppear { focus = .email }
            action(.authEmailSubmit, id: "auth.send", disabled: email.isEmpty, run: send)
        }
        Section {
            Text(Copy.text(.authSafety))
            Text(Copy.text(.authAdults))
        }
        .font(.footnote)
    }

    @ViewBuilder
    private func codeStep(_ pending: PendingCode) -> some View {
        Section {
            Text(Copy.text(.authCodeTitle))
                .font(.title2.bold())
                .accessibilityAddTraits(.isHeader)
            Text(Copy.text(.authCodeBody, ["minutes": String(pending.minutes)]))
            problem
        }
        Section(Copy.text(.authCodeLabel)) {
            TextField(Copy.text(.authCodeLabel), text: $code)
                .textContentType(.oneTimeCode)
                .keyboardType(.numberPad)
                .focused($focus, equals: .code)
                .accessibilityIdentifier("auth.code")
                .onAppear { focus = .code }
            action(.authCodeSubmit, id: "auth.enter", disabled: code.isEmpty, run: enter)
        }
        Section {
            Button(Copy.text(.authCodeAgain)) {
                code = ""
                model.askForAnotherCode()
            }
            .disabled(model.busy)
        }
    }

    @ViewBuilder
    private var problem: some View {
        if let error = model.error {
            Label(Copy.text(error.copyKey), systemImage: "exclamationmark.circle.fill")
                .fontWeight(.semibold)
                .accessibilityIdentifier("auth.error")
        }
    }

    private func action(_ key: Copy.Key, id: String, disabled: Bool, run: @escaping () -> Void) -> some View {
        Button(action: run) {
            HStack(spacing: 12) {
                if model.busy { ProgressView() }
                Text(Copy.text(model.busy ? .authLoading : key))
            }
        }
        .disabled(disabled || model.busy)
        .accessibilityIdentifier(id)
    }

    private func send() {
        code = ""
        Task { await model.sendCode(to: email) }
    }

    private func enter() {
        Task { await model.enter(code: code) }
    }
}

struct AccountSection: View {
    let model: AuthModel

    var body: some View {
        Section(Copy.text(.authSessionTitle)) {
            switch model.account {
            case .loading:
                ProgressView()
            case .signedOut:
                Button(Copy.text(.authStart), action: model.beginSignIn)
                    .accessibilityIdentifier("auth.start")
            case .signedIn:
                Label(Copy.text(.authSessionSignedIn), systemImage: "person.crop.circle")
                Text(Copy.text(.authSessionChannel))
                    .foregroundStyle(.secondary)
                signOut
            case .unknown:
                Label(Copy.text(.authSessionUnknown), systemImage: "exclamationmark.triangle.fill")
                signOut
            }
        }
    }

    private var signOut: some View {
        Button(Copy.text(.authSignOut), role: .destructive) {
            Task { await model.signOut() }
        }
        .disabled(model.busy)
        .accessibilityIdentifier("auth.signOut")
    }
}

extension AuthError {
    var copyKey: Copy.Key {
        switch self {
        case .invalidEmail: .authErrorInvalidEmail
        case .invalidCode: .authErrorInvalidCode
        case .tooManyRequests: .authErrorTooManyRequests
        case .unavailable: .authErrorUnavailable
        case .connection: .authErrorConnection
        case .storage: .authErrorStorage
        }
    }
}
