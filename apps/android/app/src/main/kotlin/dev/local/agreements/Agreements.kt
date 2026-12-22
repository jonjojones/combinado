package dev.local.agreements

import dev.local.agreements.api.apis.AgreementsApi
import dev.local.agreements.api.infrastructure.ApiResponse
import dev.local.agreements.api.infrastructure.ClientError
import dev.local.agreements.api.infrastructure.Serializer
import dev.local.agreements.api.infrastructure.ServerError
import dev.local.agreements.api.infrastructure.Success
import dev.local.agreements.api.models.Affirmation
import dev.local.agreements.api.models.Agreement
import dev.local.agreements.api.models.AgreementSummary
import dev.local.agreements.api.models.FieldProblem
import dev.local.agreements.api.models.NewAgreement
import dev.local.agreements.api.models.ReportRequest
import dev.local.agreements.api.models.SendRequest
import dev.local.agreements.api.models.Terms
import kotlinx.coroutines.CancellationException
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonObject
import okhttp3.OkHttpClient

/** What went wrong, from the API's stable codes only, never its message. */
data class AgreementError(val kind: Kind, val fields: List<FieldProblem> = emptyList()) {
    enum class Kind {
        Unauthenticated, NotFound, Conflict, Closed, NoChange, InvitationRefused, InvitationClosed,
        InviteeEmailRequired, InvalidEmail, AdultRequired, MethodRequired, TooManyRequests, Unavailable,
        InvalidTerms, Connection, Storage,
    }

    companion object {
        fun of(code: String, fields: List<FieldProblem> = emptyList()): AgreementError =
            when (code) {
                "unauthenticated" -> AgreementError(Kind.Unauthenticated)
                "not_found" -> AgreementError(Kind.NotFound)
                "not_draft", "not_open", "stale_draft", "content_unavailable", "not_allowed" -> AgreementError(Kind.Conflict)
                "closed" -> AgreementError(Kind.Closed)
                "no_change" -> AgreementError(Kind.NoChange)
                "invitation_refused" -> AgreementError(Kind.InvitationRefused)
                "invitation_closed" -> AgreementError(Kind.InvitationClosed)
                "invitee_email_required" -> AgreementError(Kind.InviteeEmailRequired)
                "invalid_email" -> AgreementError(Kind.InvalidEmail)
                "adult_required" -> AgreementError(Kind.AdultRequired)
                "method_required" -> AgreementError(Kind.MethodRequired)
                "too_many_requests" -> AgreementError(Kind.TooManyRequests)
                "unavailable", "sign_in_unavailable" -> AgreementError(Kind.Unavailable)
                "invalid_terms" -> AgreementError(Kind.InvalidTerms, fields)
                else -> AgreementError(Kind.Connection)
            }

        /** Reads an error answer's code and field problems. The rest of the body is ignored. */
        fun fromAnswer(status: Int, body: Any?): AgreementError {
            val answer = try {
                (body as? String)?.let { Json.parseToJsonElement(it).jsonObject }
            } catch (_: Exception) {
                null
            }
            val code = (answer?.get("code") as? JsonPrimitive)?.contentOrNull
            val fields = answer?.get("fields")?.let {
                try {
                    Serializer.kotlinxSerializationJson.decodeFromJsonElement(ListSerializer(FieldProblem.serializer()), it)
                } catch (_: Exception) {
                    null
                }
            }.orEmpty()
            return when {
                code != null -> of(code, fields)
                status == 401 -> AgreementError(Kind.Unauthenticated)
                status == 503 -> AgreementError(Kind.Unavailable)
                else -> AgreementError(Kind.Connection)
            }
        }
    }
}

/** Carries an [AgreementError] and nothing else: no message, so nothing private can be logged. */
class AgreementFailure(val error: AgreementError) : Exception() {
    override fun fillInStackTrace(): Throwable = this
}

class SentResult(val agreement: Agreement, val link: String?) {
    override fun toString() = "SentResult(redacted)" // the link is a secret
}

interface AgreementsService {
    suspend fun list(): List<AgreementSummary>
    suspend fun create(terms: Terms): Agreement
    suspend fun get(id: String): Agreement
    suspend fun startDraft(id: String): Agreement
    suspend fun edit(id: String, version: String, terms: Terms): Agreement
    suspend fun send(id: String, version: String, adult: Boolean, method: Boolean, inviteeEmail: String?): SentResult
    suspend fun accept(id: String, version: String, adult: Boolean, method: Boolean): Agreement
    suspend fun decline(id: String, version: String): Agreement
    suspend fun withdraw(id: String, version: String): Agreement
    suspend fun renewLink(id: String): String
    suspend fun block(id: String, on: Boolean)
    suspend fun report(id: String, reason: ReportRequest.Reason)
}

/**
 * Every failure is thrown as an [AgreementFailure]. Answers and errors are never logged: they carry
 * terms, emails and share links. Only the WithHttpInfo calls are used, as in [ApiAuthService].
 */
class ApiAgreementsService(
    private val baseUrl: String,
    private val webUrl: String,
    private val store: SessionStore,
    private val client: OkHttpClient = privateHttpClient(),
) : AgreementsService {
    // A new instance for each call: the generated class otherwise falls back to a global token.
    private suspend fun api(): AgreementsApi {
        val token = try {
            store.read()
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            throw AgreementFailure(AgreementError(AgreementError.Kind.Storage))
        } ?: throw AgreementFailure(AgreementError(AgreementError.Kind.Unauthenticated))
        return AgreementsApi(baseUrl, client).apply { accessTokenProvider = { token } }
    }

    private suspend fun <T> call(request: suspend (AgreementsApi) -> ApiResponse<T?>): T? {
        val api = api()
        val response = try {
            request(api)
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            throw AgreementFailure(AgreementError(AgreementError.Kind.Connection))
        }
        @Suppress("UNCHECKED_CAST")
        return when (response) {
            is Success<*> -> response.data as T?
            is ClientError<*> -> throw AgreementFailure(AgreementError.fromAnswer(response.statusCode, response.body))
            is ServerError<*> -> throw AgreementFailure(AgreementError.fromAnswer(response.statusCode, response.body))
            else -> throw AgreementFailure(AgreementError(AgreementError.Kind.Connection))
        }
    }

    private suspend fun <T : Any> value(request: suspend (AgreementsApi) -> ApiResponse<T?>): T =
        call(request) ?: throw AgreementFailure(AgreementError(AgreementError.Kind.Connection))

    override suspend fun list() = value { it.listAgreementsWithHttpInfo() }.items

    override suspend fun create(terms: Terms) = value { it.createAgreementWithHttpInfo(NewAgreement(terms)) }

    override suspend fun get(id: String) = value { it.getAgreementWithHttpInfo(id) }

    override suspend fun startDraft(id: String) = value { it.startDraftWithHttpInfo(id) }

    override suspend fun edit(id: String, version: String, terms: Terms) =
        value { it.editDraftWithHttpInfo(id, version, terms) }

    override suspend fun send(id: String, version: String, adult: Boolean, method: Boolean, inviteeEmail: String?): SentResult {
        val sent = value { it.sendVersionWithHttpInfo(id, version, SendRequest(adult, method, inviteeEmail)) }
        return SentResult(sent.agreement, sent.invitation?.let { shareLink(it.token) })
    }

    override suspend fun accept(id: String, version: String, adult: Boolean, method: Boolean) =
        value { it.acceptVersionWithHttpInfo(id, version, Affirmation(adult, method)) }

    override suspend fun decline(id: String, version: String) = value { it.declineVersionWithHttpInfo(id, version) }

    override suspend fun withdraw(id: String, version: String) = value { it.withdrawVersionWithHttpInfo(id, version) }

    override suspend fun renewLink(id: String) = shareLink(value { it.renewInvitationWithHttpInfo(id) }.token)

    override suspend fun block(id: String, on: Boolean) {
        call { if (on) it.blockCreatorWithHttpInfo(id) else it.unblockCreatorWithHttpInfo(id) }
    }

    override suspend fun report(id: String, reason: ReportRequest.Reason) {
        call { it.reportAgreementWithHttpInfo(id, ReportRequest(reason)) }
    }

    private fun shareLink(token: String) = webUrl.trimEnd('/') + "/c/" + token
}
