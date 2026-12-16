package dev.local.agreements

import dev.local.agreements.api.infrastructure.Serializer
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import dev.local.agreements.api.models.Error as ApiError

class HealthTest {
    private fun shared(path: String) = File("../../../packages/shared/$path").readText()

    private fun check(status: Int, body: String): HealthState {
        val client = OkHttpClient.Builder().addInterceptor { chain ->
            Response.Builder()
                .request(chain.request())
                .protocol(Protocol.HTTP_1_1)
                .code(status)
                .message("stub")
                .header("Content-Type", "application/json")
                .body(body.toResponseBody("application/json".toMediaType()))
                .build()
        }.build()
        return runBlocking { ApiHealthChecker("http://api.test", client).check() }
    }

    @Test
    fun decodesHealthyFixture() {
        assertEquals(HealthState.Ok("0.1.0"), check(200, shared("fixtures/health.ok.json")))
    }

    @Test
    fun decodesDegradedFixture() {
        assertEquals(HealthState.Degraded("0.1.0"), check(503, shared("fixtures/health.degraded.json")))
    }

    @Test
    fun decodesErrorFixture() {
        val error = Serializer.kotlinxSerializationJson
            .decodeFromString(ApiError.serializer(), shared("fixtures/error.not_found.json"))
        assertEquals("not_found", error.code)
    }

    @Test
    fun failsClosedOnUnexpectedAnswers() {
        assertEquals(HealthState.Unreachable, check(200, "{}"))
        assertEquals(HealthState.Unreachable, check(500, shared("fixtures/error.not_found.json")))
    }

    @Test
    fun everyStringIsInTheSharedFile() {
        val copy = Copy(shared("strings/pt-BR.json"))
        Copy.Key.entries.forEach { assertTrue("missing ${it.id}", copy.table.containsKey(it.id)) }
        assertEquals("Versão 1.2.3", copy.text(Copy.Key.HealthVersion, mapOf("version" to "1.2.3")))
    }

    @Test
    fun copyMakesNoProhibitedClaim() {
        val text = Copy(shared("strings/pt-BR.json")).table.values.joinToString("\n").lowercase()
        Json.parseToJsonElement(shared("fixtures/prohibited-claims.json")).jsonArray.forEach {
            assertFalse(text.contains(it.jsonPrimitive.content))
        }
    }
}
