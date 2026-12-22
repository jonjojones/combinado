package dev.local.agreements

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.yield
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Protocol
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import okio.Buffer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import java.io.IOException

class AuthTest {
    private fun fixture(name: String) = File("../../../packages/shared/fixtures/$name").readText()

    private var authorization: String? = null
    private var sent = ""

    private fun service(status: Int, body: String): ApiAuthService {
        val client = OkHttpClient.Builder().addInterceptor { chain ->
            authorization = chain.request().header("Authorization")
            sent = chain.request().body?.let { Buffer().also(it::writeTo).readUtf8() }.orEmpty()
            Response.Builder()
                .request(chain.request())
                .protocol(Protocol.HTTP_1_1)
                .code(status)
                .message("stub")
                .header("Content-Type", "application/json")
                .body(body.toResponseBody("application/json".toMediaType()))
                .build()
        }.build()
        return ApiAuthService("http://api.test", client)
    }

    @Test
    fun decodesFixtures() = runBlocking {
        val started = service(202, fixture("auth.challenge.json")).start("a@example.com")
        assertEquals(10, (started as AuthResult.Done).value.minutes)
        val finished = service(201, fixture("auth.created_session.json")).finish("id", "123456")
        assertEquals("fixture-token-not-a-credential", (finished as AuthResult.Done).value)
        assertFalse(finished.toString().contains("fixture-token"))
        assertEquals(SessionCheck.Valid, service(200, fixture("auth.session.json")).check("t"))
    }

    @Test
    fun sendsTheTokenOnlyWhereNeededAndCleansPastedCodes() = runBlocking {
        service(200, fixture("auth.session.json")).check("abc")
        assertEquals("Bearer abc", authorization)
        service(201, fixture("auth.created_session.json")).finish("id", " 123 4-56 ")
        assertNull(authorization)
        assertTrue(sent.contains("\"123456\""))
    }

    @Test
    fun mapsErrorsAndTellsOutageFromSignOut() = runBlocking {
        val body = fixture("error.invalid_code.json")
        assertEquals(AuthResult.Failed(AuthError.InvalidCode), service(401, body).finish("id", "1"))
        assertEquals(AuthResult.Failed(AuthError.TooManyRequests), service(429, body).start("a"))
        assertEquals(AuthResult.Failed(AuthError.Unavailable), service(503, body).start("a"))
        assertEquals(SessionCheck.Invalid, service(401, body).check("t"))
        assertEquals(SessionCheck.Unknown, service(500, body).check("t"))
    }

    private class FakeStore(var token: String? = null, val failsToSave: Boolean = false) : SessionStore {
        override suspend fun read() = token
        override suspend fun clear() {
            token = null
        }

        override suspend fun save(token: String) {
            if (failsToSave) throw IOException()
            this.token = token
        }
    }

    private class FakeService(val result: SessionCheck, val gate: CompletableDeferred<Unit>? = null) : AuthService {
        val revoked = mutableListOf<String>()
        override suspend fun start(email: String) = AuthResult.Done(PendingCode("id", 10))
        override suspend fun finish(challengeId: String, code: String) = AuthResult.Done("new")
        override suspend fun check(token: String): SessionCheck {
            gate?.await()
            return result
        }

        override suspend fun revoke(token: String) {
            revoked += token
        }
    }

    @Test
    fun outageKeepsTheSessionAndRejectionClearsIt() = runBlocking {
        val store = FakeStore("old")
        val offline = AuthModel(FakeService(SessionCheck.Unknown), store)
        offline.refresh()
        assertEquals(AccountState.Unknown, offline.state.value.account)
        assertEquals("old", store.token)

        val rejected = AuthModel(FakeService(SessionCheck.Invalid), store)
        rejected.refresh()
        assertEquals(AccountState.SignedOut, rejected.state.value.account)
        assertNull(store.token)
    }

    @Test
    fun staleCheckCannotUndoANewSignIn() = runBlocking {
        val gate = CompletableDeferred<Unit>()
        val store = FakeStore("old")
        val model = AuthModel(FakeService(SessionCheck.Invalid, gate), store)
        val check = launch { model.refresh() }
        yield()
        model.sendCode("a@example.com")
        model.enterCode("123456")
        gate.complete(Unit)
        check.join()
        assertEquals(AccountState.SignedIn, model.state.value.account)
        assertEquals("new", store.token)
    }

    /** Holds start and finish until the test lets them answer. */
    private class SlowService : AuthService {
        val started = CompletableDeferred<Unit>()
        val finished = CompletableDeferred<Unit>()
        val revoked = mutableListOf<String>()
        override suspend fun start(email: String): AuthResult<PendingCode> {
            started.await()
            return AuthResult.Done(PendingCode("id", 10))
        }

        override suspend fun finish(challengeId: String, code: String): AuthResult<String> {
            finished.await()
            return AuthResult.Done("late")
        }

        override suspend fun check(token: String) = SessionCheck.Invalid
        override suspend fun revoke(token: String) {
            revoked += token
        }
    }

    @Test
    fun cancelWhileCheckingTheCodeStoresNothingAndRevokes() = runBlocking {
        val service = SlowService()
        val store = FakeStore()
        val model = AuthModel(service, store)
        model.refresh()
        model.beginSignIn()
        service.started.complete(Unit)
        model.sendCode("a@example.com")
        val entering = launch { model.enterCode("123456") }
        yield()
        model.cancelSignIn()
        service.finished.complete(Unit)
        entering.join()
        assertEquals(AccountState.SignedOut, model.state.value.account)
        assertFalse(model.state.value.signingIn)
        assertNull(store.token)
        assertEquals(listOf("late"), service.revoked.toList())
    }

    @Test
    fun lateCodeRequestAfterCancelLeavesNoPendingCode() = runBlocking {
        val service = SlowService()
        val model = AuthModel(service, FakeStore())
        model.beginSignIn()
        val sending = launch { model.sendCode("a@example.com") }
        yield()
        model.cancelSignIn()
        model.beginSignIn() // a new attempt must start clean too
        service.started.complete(Unit)
        sending.join()
        assertNull(model.state.value.pending)
        assertFalse(model.state.value.busy)
    }

    @Test
    fun tokenThatCannotBeStoredIsRevoked() = runBlocking {
        val service = FakeService(SessionCheck.Valid)
        val model = AuthModel(service, FakeStore(failsToSave = true))
        model.sendCode("a@example.com")
        model.enterCode("123456")
        assertEquals(AuthError.Storage, model.state.value.error)
        assertEquals(listOf("new"), service.revoked.toList())
    }
}
