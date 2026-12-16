package dev.local.agreements

import dev.local.agreements.api.apis.SystemApi
import dev.local.agreements.api.infrastructure.Serializer
import dev.local.agreements.api.infrastructure.ServerError
import dev.local.agreements.api.infrastructure.Success
import dev.local.agreements.api.models.Health
import dev.local.agreements.api.models.HealthStatus
import kotlinx.coroutines.CancellationException
import okhttp3.CookieJar
import okhttp3.OkHttpClient
import java.util.concurrent.TimeUnit

sealed interface HealthState {
    data object Loading : HealthState
    data class Ok(val version: String) : HealthState
    data class Degraded(val version: String) : HealthState
    data object Unreachable : HealthState
}

fun interface HealthChecker {
    suspend fun check(): HealthState
}

/** No disk cache and no cookies. */
fun privateHttpClient(): OkHttpClient =
    OkHttpClient.Builder()
        .cache(null)
        .cookieJar(CookieJar.NO_COOKIES)
        .callTimeout(5, TimeUnit.SECONDS)
        .build()

class ApiHealthChecker(baseUrl: String, client: OkHttpClient = privateHttpClient()) : HealthChecker {
    private val api = SystemApi(baseUrl, client)

    override suspend fun check(): HealthState =
        try {
            when (val response = api.getHealthWithHttpInfo()) {
                is Success<*> -> (response.data as? Health).toState()
                is ServerError<*> ->
                    if (response.statusCode == 503) decode(response.body).toState() else HealthState.Unreachable
                else -> HealthState.Unreachable
            }
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            // Never log the error: URLs and bodies can carry private data.
            HealthState.Unreachable
        }

    private fun decode(body: Any?): Health? =
        (body as? String)?.let { Serializer.kotlinxSerializationJson.decodeFromString(Health.serializer(), it) }

    private fun Health?.toState(): HealthState =
        when (this?.status) {
            HealthStatus.ok -> HealthState.Ok(version)
            HealthStatus.degraded -> HealthState.Degraded(version)
            null -> HealthState.Unreachable
        }
}
