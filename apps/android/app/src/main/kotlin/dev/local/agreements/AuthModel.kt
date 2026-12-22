package dev.local.agreements

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update

enum class AccountState { Loading, SignedOut, SignedIn, Unknown }

data class AuthState(
    val account: AccountState = AccountState.Loading,
    val signingIn: Boolean = false,
    val pending: PendingCode? = null,
    val error: AuthError? = null,
    val busy: Boolean = false,
)

class AuthModel(private val service: AuthService, private val store: SessionStore) {
    private val mutableState = MutableStateFlow(AuthState())
    val state: StateFlow<AuthState> = mutableState.asStateFlow()

    /** A check that started before a sign-in or sign-out must not overwrite its result. */
    private var generation = 0

    /** Each sign-in attempt has a number. A result that arrives after Cancel belongs to an old one. */
    private var signIns = 0

    suspend fun refresh() {
        val mine = ++generation
        val token = try {
            store.read()
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            if (mine == generation) setAccount(AccountState.Unknown)
            return
        }
        val check = token?.let { service.check(it) } ?: SessionCheck.Invalid
        if (mine != generation) return
        when (check) {
            SessionCheck.Valid -> setAccount(AccountState.SignedIn)
            SessionCheck.Unknown -> setAccount(AccountState.Unknown)
            SessionCheck.Invalid -> {
                setAccount(AccountState.SignedOut)
                if (token != null) attempt { store.clear() }
            }
        }
    }

    fun beginSignIn() {
        signIns++
        mutableState.update { it.copy(signingIn = true, pending = null, error = null) }
    }

    fun cancelSignIn() {
        signIns++
        mutableState.update { it.copy(signingIn = false, pending = null, error = null) }
    }

    fun askForAnotherCode() {
        signIns++
        mutableState.update { it.copy(pending = null, error = null) }
    }

    suspend fun sendCode(email: String) = whileBusy {
        val mine = signIns
        val result = service.start(email)
        if (mine != signIns) return@whileBusy
        when (result) {
            is AuthResult.Done -> mutableState.update { it.copy(pending = result.value) }
            is AuthResult.Failed -> mutableState.update { it.copy(error = result.error) }
        }
    }

    suspend fun enterCode(code: String) = whileBusy {
        val mine = signIns
        val pending = state.value.pending ?: return@whileBusy
        when (val result = service.finish(pending.challengeId, code)) {
            is AuthResult.Failed -> if (mine == signIns) mutableState.update { it.copy(error = result.error) }
            is AuthResult.Done -> {
                // Cancelled while the code was checked: keep nothing and end the session it opened.
                if (mine != signIns) {
                    service.revoke(result.value)
                    return@whileBusy
                }
                generation++
                val saved = attempt { store.save(result.value) }
                if (saved && mine == signIns) {
                    generation++
                    mutableState.update {
                        it.copy(account = AccountState.SignedIn, signingIn = false, pending = null)
                    }
                    return@whileBusy
                }
                if (saved) attempt { store.clear() } // cancelled while saving
                service.revoke(result.value)
                if (mine == signIns) mutableState.update { it.copy(error = AuthError.Storage) }
            }
        }
    }

    suspend fun signOut() = whileBusy {
        generation++
        var token: String? = null
        attempt { token = store.read() } // an unreadable token must still be forgettable
        if (attempt { store.clear() }) {
            generation++
            setAccount(AccountState.SignedOut)
            token?.let { service.revoke(it) }
        } else {
            setAccount(AccountState.Unknown)
        }
    }

    private fun setAccount(account: AccountState) = mutableState.update { it.copy(account = account) }

    private suspend fun whileBusy(work: suspend () -> Unit) {
        if (state.value.busy) return
        mutableState.update { it.copy(busy = true, error = null) }
        try {
            work()
        } finally {
            mutableState.update { it.copy(busy = false) }
        }
    }

    private suspend fun attempt(work: suspend () -> Unit): Boolean =
        try {
            work()
            true
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            false
        }
}
