import Foundation
import Security

struct SessionStoreError: Error {}

protocol SessionStoring: Sendable {
    /// Throws when the store cannot be read, which is not the same as being signed out.
    func read() throws -> String?
    func save(_ token: String) throws
    func clear() throws
}

/// The token lives in the Keychain, on this device only: no backups and no iCloud sync.
struct KeychainSessionStore: SessionStoring {
    let service: String

    private var query: [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: "session",
            kSecAttrSynchronizable as String: false,
        ]
    }

    func read() throws -> String? {
        var query = query
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var item: CFTypeRef?
        switch SecItemCopyMatching(query as CFDictionary, &item) {
        case errSecSuccess:
            guard let data = item as? Data, let token = String(data: data, encoding: .utf8) else {
                throw SessionStoreError()
            }
            return token
        case errSecItemNotFound: return nil
        default: throw SessionStoreError()
        }
    }

    func save(_ token: String) throws {
        let values: [String: Any] = [
            kSecValueData as String: Data(token.utf8),
            kSecAttrAccessible as String: kSecAttrAccessibleWhenUnlockedThisDeviceOnly,
        ]
        var status = SecItemUpdate(query as CFDictionary, values as CFDictionary)
        if status == errSecItemNotFound {
            status = SecItemAdd(query.merging(values) { _, new in new } as CFDictionary, nil)
        }
        guard status == errSecSuccess else { throw SessionStoreError() }
    }

    func clear() throws {
        let status = SecItemDelete(query as CFDictionary)
        guard status == errSecSuccess || status == errSecItemNotFound else { throw SessionStoreError() }
    }
}

/// The Keychain outlives uninstalling, so a fresh install must not inherit a session.
func forgetSessionOfPreviousInstall(store: any SessionStoring, defaults: UserDefaults = .standard) {
    let key = "installed"
    guard !defaults.bool(forKey: key) else { return }
    if (try? store.clear()) != nil {
        defaults.set(true, forKey: key)
    }
}
