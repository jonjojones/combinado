package dev.local.agreements

import dev.local.agreements.api.apis.AuthApi
import dev.local.agreements.api.infrastructure.ClientError
import dev.local.agreements.api.infrastructure.ServerError
import dev.local.agreements.api.infrastructure.Success
import dev.local.agreements.api.models.Challenge
import dev.local.agreements.api.models.CreateSessionRequest
import dev.local.agreements.api.models.CreatedSession
import dev.local.agreements.api.models.EmailChallengeRequest
import dev.local.agreements.api.models.Session
import kotlinx.coroutines.CancellationException
import okhttp3.OkHttpClient

data class PendingCode(val challengeId: String, val minutes: Int)

enum class AuthError { InvalidEmail, InvalidCode, TooManyRequests, Unavailable, Connection, Storage }

/** An outage ([Unknown]) must not look like being signed out. */
enum class SessionCheck { Valid, Invalid, Unknown }

sealed interface AuthResult<out T> {
    data class Done<T>(val value: T) : AuthResult<T> {
        override fun toString() = "Done(redacted)" // the value can be a token
    }

    data class Failed(val error: AuthError) : AuthResult<Nothing>
}

interface AuthService {
    suspend fun start(email: String): AuthResult<PendingCode>
    suspend fun finish(challengeId: String, code: String): AuthResult<String>
    suspend fun check(token: String): SessionCheck
    suspend fun revoke(token: String)
}

/**
 * Errors from here are never logged. The generated exceptions and toString() methods quote
 * bodies, so only the WithHttpInfo calls are used and their results are never printed.
 */
class ApiAuthService(private val baseUrl: String, private val client: OkHttpClient = privateHttpClient()) : AuthService {
    // A new instance for each call: the generated class otherwise falls back to a global token.
    private fun api(token: String? = null) = AuthApi(baseUrl, client).apply { accessTokenProvider = { token } }

    override suspend fun start(email: String): AuthResult<PendingCode> =
        guarded(AuthResult.Failed(AuthError.Connection)) {
            when (val response = api().createEmailChallengeWithHttpInfo(EmailChallengeRequest(email))) {
                is Success<*> -> (response.data as? Challenge)
                    ?.let { AuthResult.Done(PendingCode(it.challengeId, it.expiresInSeconds / 60)) }
                    ?: AuthResult.Failed(AuthError.Connection)
                is ClientError<*> -> AuthResult.Failed(
                    when (response.statusCode) {
                        400 -> AuthError.InvalidEmail
                        429 -> AuthError.TooManyRequests
                        else -> AuthError.Connection
                    },
                )
                is ServerError<*> -> serverFailure(response.statusCode)
                else -> AuthResult.Failed(AuthError.Connection)
            }
        }

    override suspend fun finish(challengeId: String, code: String): AuthResult<String> =
        guarded(AuthResult.Failed(AuthError.Connection)) {
            val digits = code.filterNot { it.isWhitespace() || it == '-' } // pasted codes often carry them
            when (val response = api().createSessionWithHttpInfo(CreateSessionRequest(challengeId, digits))) {
                is Success<*> -> (response.data as? CreatedSession)
                    ?.let { AuthResult.Done(it.token) }
                    ?: AuthResult.Failed(AuthError.Connection)
                is ClientError<*> -> AuthResult.Failed(
                    if (response.statusCode == 400 || response.statusCode == 401) AuthError.InvalidCode else AuthError.Connection,
                )
                is ServerError<*> -> serverFailure(response.statusCode)
                else -> AuthResult.Failed(AuthError.Connection)
            }
        }

    override suspend fun check(token: String): SessionCheck =
        guarded(SessionCheck.Unknown) {
            when (val response = api(token).getSessionWithHttpInfo()) {
                is Success<*> -> if (response.data is Session) SessionCheck.Valid else SessionCheck.Unknown
                is ClientError<*> -> if (response.statusCode == 401) SessionCheck.Invalid else SessionCheck.Unknown
                else -> SessionCheck.Unknown
            }
        }

    override suspend fun revoke(token: String) {
        // If this fails, the device still forgets the token and the session expires by itself.
        guarded(Unit) {
            api(token).revokeSessionWithHttpInfo()
            Unit
        }
    }

    private fun serverFailure(status: Int) =
        AuthResult.Failed(if (status == 503) AuthError.Unavailable else AuthError.Connection)

    private suspend fun <T> guarded(fallback: T, call: suspend () -> T): T =
        try {
            call()
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            fallback
        }
}
