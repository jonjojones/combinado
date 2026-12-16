package dev.local.agreements

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

/** The pt-BR strings shared by every client (packages/shared/strings/pt-BR.json). */
class Copy(json: String) {
    enum class Key(val id: String) {
        Tagline("tagline"),
        HealthTitle("health.title"),
        HealthLoading("health.loading"),
        HealthOk("health.ok"),
        HealthDegraded("health.degraded"),
        HealthUnreachable("health.unreachable"),
        HealthVersion("health.version"),
        HealthRetry("health.retry"),
        AuthStart("auth.start"),
        AuthEmailTitle("auth.email.title"),
        AuthEmailBody("auth.email.body"),
        AuthEmailLabel("auth.email.label"),
        AuthEmailSubmit("auth.email.submit"),
        AuthSafety("auth.safety"),
        AuthAdults("auth.adults"),
        AuthCodeTitle("auth.code.title"),
        AuthCodeBody("auth.code.body"),
        AuthCodeLabel("auth.code.label"),
        AuthCodeSubmit("auth.code.submit"),
        AuthCodeAgain("auth.code.again"),
        AuthCancel("auth.cancel"),
        AuthLoading("auth.loading"),
        AuthSessionTitle("auth.session.title"),
        AuthSessionSignedIn("auth.session.signed_in"),
        AuthSessionChannel("auth.session.channel"),
        AuthSessionUnknown("auth.session.unknown"),
        AuthSignOut("auth.sign_out"),
        AuthErrorInvalidEmail("auth.error.invalid_email"),
        AuthErrorInvalidCode("auth.error.invalid_code"),
        AuthErrorTooManyRequests("auth.error.too_many_requests"),
        AuthErrorUnavailable("auth.error.unavailable"),
        AuthErrorConnection("auth.error.connection"),
        AuthErrorStorage("auth.error.storage"),
    }

    val table: Map<String, String> =
        Json.parseToJsonElement(json).jsonObject.mapValues { it.value.jsonPrimitive.content }

    fun text(key: Key, values: Map<String, String> = emptyMap()): String =
        values.entries.fold(table[key.id] ?: key.id) { text, (name, value) ->
            text.replace("{$name}", value)
        }
}
