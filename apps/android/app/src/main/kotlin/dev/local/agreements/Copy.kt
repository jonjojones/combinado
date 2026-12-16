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
    }

    val table: Map<String, String> =
        Json.parseToJsonElement(json).jsonObject.mapValues { it.value.jsonPrimitive.content }

    fun text(key: Key, values: Map<String, String> = emptyMap()): String =
        values.entries.fold(table[key.id] ?: key.id) { text, (name, value) ->
            text.replace("{$name}", value)
        }
}
