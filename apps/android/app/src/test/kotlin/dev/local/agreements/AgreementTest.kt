package dev.local.agreements

import dev.local.agreements.api.infrastructure.Serializer
import dev.local.agreements.api.models.Agreement
import dev.local.agreements.api.models.AgreementSummary
import dev.local.agreements.api.models.FieldProblem
import dev.local.agreements.api.models.ReportRequest
import dev.local.agreements.api.models.Role
import dev.local.agreements.api.models.SentAgreement
import dev.local.agreements.api.models.Terms
import kotlinx.coroutines.runBlocking
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Protocol
import okhttp3.Request
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File

class AgreementTest {
    private fun shared(path: String) = File("../../../packages/shared/$path").readText()
    private val json = Serializer.kotlinxSerializationJson

    private class MemoryStore(var token: String? = "secret-token") : SessionStore {
        override suspend fun read() = token
        override suspend fun save(token: String) {
            this.token = token
        }
        override suspend fun clear() {
            token = null
        }
    }

    /** Answers every request with [status] and [body], and remembers the requests. */
    private fun service(status: Int, body: String, store: SessionStore = MemoryStore(), seen: MutableList<Request> = mutableListOf()) =
        ApiAgreementsService(
            "http://api.test",
            "https://web.test/",
            store,
            OkHttpClient.Builder().addInterceptor { chain ->
                seen += chain.request()
                Response.Builder()
                    .request(chain.request())
                    .protocol(Protocol.HTTP_1_1)
                    .code(status)
                    .message("stub")
                    .header("Content-Type", "application/json")
                    .body(body.toResponseBody("application/json".toMediaType()))
                    .build()
            }.build(),
        )

    private suspend fun failure(call: suspend () -> Unit): AgreementError {
        try {
            call()
        } catch (f: AgreementFailure) {
            return f.error
        }
        fail("expected a failure")
        error("unreachable")
    }

    @Test
    fun decodesAgreementFixtures() {
        val agreement = json.decodeFromString(Agreement.serializer(), shared("fixtures/agreement.json"))
        assertTrue(agreement.versions.isNotEmpty())
        val list = runBlocking { service(200, shared("fixtures/agreement.list.json")).list() }
        assertTrue(list.isNotEmpty())
        val sent = json.decodeFromString(SentAgreement.serializer(), shared("fixtures/agreement.sent.json"))
        assertTrue(sent.invitation != null)
    }

    @Test
    fun sendsTheTokenAndBuildsTheShareLink() {
        val seen = mutableListOf<Request>()
        val sent = runBlocking {
            service(200, shared("fixtures/agreement.sent.json"), seen = seen).send("a 1", "v1", adult = true, method = true, inviteeEmail = null)
        }
        val token = json.decodeFromString(SentAgreement.serializer(), shared("fixtures/agreement.sent.json")).invitation!!.token
        assertEquals("https://web.test/c/$token", sent.link)
        assertEquals("Bearer secret-token", seen.single().header("Authorization"))
        assertEquals("/v1/agreements/a%201/versions/v1/send", seen.single().url.encodedPath)
        assertFalse(sent.toString().contains(token))
    }

    @Test
    fun mapsErrorsFromCodesOnly() {
        val invalid = runBlocking { failure { service(400, shared("fixtures/error.invalid_terms.json")).get("a") } }
        assertEquals(AgreementError.Kind.InvalidTerms, invalid.kind)
        assertTrue(invalid.fields.isNotEmpty())
        assertEquals(AgreementError.Kind.NotFound, runBlocking { failure { service(404, shared("fixtures/error.not_found.json")).get("a") } }.kind)
        assertEquals(AgreementError.Kind.Unauthenticated, runBlocking { failure { service(401, "not json").list() } }.kind)
        assertEquals(AgreementError.Kind.Unavailable, runBlocking { failure { service(503, "").list() } }.kind)
        assertEquals(AgreementError.Kind.Connection, runBlocking { failure { service(500, "{\"code\":\"internal\"}").list() } }.kind)
        assertEquals(AgreementError.Kind.Conflict, AgreementError.of("stale_draft").kind)
    }

    @Test
    fun noTokenMeansSignedOutWithoutCallingTheApi() {
        val seen = mutableListOf<Request>()
        val error = runBlocking { failure { service(200, "{}", MemoryStore(null), seen).list() } }
        assertEquals(AgreementError.Kind.Unauthenticated, error.kind)
        assertTrue(seen.isEmpty())
    }

    @Test
    fun emptyAnswersAreFineForBlockAndReport() {
        runBlocking {
            service(204, "").block("a", on = true)
            service(204, "").report("a", ReportRequest.Reason.spam)
        }
    }

    @Test
    fun readsBrazilianAmounts() {
        assertEquals(0L, Money.cents(""))
        assertEquals(15000L, Money.cents("150"))
        assertEquals(150050L, Money.cents("1.500,50"))
        assertEquals(9990L, Money.cents("R$ 99,9"))
        assertNull(Money.cents("1,5,0"))
        assertNull(Money.cents("abc"))
        assertNull(Money.cents("1500.50")) // ambiguous: never guessed
        assertNull(Money.cents("9999999999999"))
        assertEquals("1500,50", Money.field(150050))
        assertEquals("", Money.field(0))
        assertEquals("R$\u00a01.500,50", Money.text(150050))
    }

    @Test
    fun datesAreNeverShifted() {
        assertEquals("05/03/2027", CalendarDate.text("2027-03-05"))
        val millis = CalendarDate.toPicker("2027-03-05")!!
        assertEquals("2027-03-05", CalendarDate.fromPicker(millis))
    }

    @Test
    fun changesListEveryEditedField() {
        val before = emptyTerms.copy(creatorName = "Ana", inviteeName = "Bruno", what = "Regar", due = "no_date")
        val after = before.copy(what = "Regar e alimentar o gato", due = "date", dueDate = "2027-01-10", amountCents = 5000, currency = "BRL")
        val list = changes(before, after, Role.invitee)
        assertEquals(listOf(Copy.Key.TermsWhat, Copy.Key.TermsDue, Copy.Key.TermsAmount), list.map { it.label })
        assertEquals("10/01/2027", list[1].after)
        val names = changes(before, before.copy(creatorName = "Ana Paula"), Role.invitee)
        assertEquals(Copy.Key.TermsOtherName, names.single().label) // the creator is the other person here
    }

    @Test
    fun everyStatusAndProblemHasCopy() {
        val copy = Copy(shared("strings/pt-BR.json"))
        DisplayStatus.entries.forEach { assertTrue(copy.table.containsKey(it.copyKey().id)) }
        assertEquals(Copy.Key.StatusAwaitingYou, DisplayStatus.AwaitingYou.copyKey())
        FieldProblem.Problem.entries.forEach { assertTrue(it.copyKey() != Copy.Key.TermsErrorInvalid || it == FieldProblem.Problem.invalid) }
        ReportRequest.Reason.entries.forEach { assertTrue(copyKeyOf("report.reason.${it.value}") != null) }
        AgreementError.Kind.entries.forEach { assertTrue(copy.table.containsKey(AgreementError(it).copyKey().id)) }
    }

    private class FakeService(private val agreement: Agreement) : AgreementsService {
        var sentEmail: String? = "unset"
        var gets = 0
        override suspend fun list(): List<AgreementSummary> = emptyList()
        override suspend fun create(terms: Terms) = agreement
        override suspend fun get(id: String): Agreement {
            gets++
            return agreement
        }
        override suspend fun startDraft(id: String) = agreement
        override suspend fun edit(id: String, version: String, terms: Terms) = agreement
        override suspend fun send(id: String, version: String, adult: Boolean, method: Boolean, inviteeEmail: String?): SentResult {
            sentEmail = inviteeEmail
            if (!adult) throw AgreementFailure(AgreementError(AgreementError.Kind.AdultRequired))
            return SentResult(agreement, "https://web.test/c/link")
        }
        override suspend fun accept(id: String, version: String, adult: Boolean, method: Boolean) = agreement
        override suspend fun decline(id: String, version: String) = agreement
        override suspend fun withdraw(id: String, version: String) = agreement
        override suspend fun renewLink(id: String) = "https://web.test/c/new"
        override suspend fun block(id: String, on: Boolean) = Unit
        override suspend fun report(id: String, reason: ReportRequest.Reason) = Unit
    }

    private fun fixture() = json.decodeFromString(Agreement.serializer(), shared("fixtures/agreement.json"))

    @Test
    fun sendKeepsTheLinkOnceAndClearsTheAffirmations() = runBlocking {
        val service = FakeService(fixture())
        val model = AgreementModel("a", service)
        model.inviteeEmail = "  "
        assertFalse(model.send("v"))
        assertEquals(AgreementError.Kind.AdultRequired, model.state.value.error?.kind)
        assertNull(service.sentEmail) // blank means "use the one from before"

        model.adult = true
        model.method = true
        model.inviteeEmail = " bruno@example.com "
        assertTrue(model.send("v"))
        assertEquals("bruno@example.com", service.sentEmail)
        assertEquals("https://web.test/c/link", model.state.value.shareLink)
        assertFalse(model.adult || model.method)
        assertEquals("", model.inviteeEmail)
        assertFalse(model.state.value.toString().contains("link"))
        model.linkShown()
        assertNull(model.state.value.shareLink)
    }

    @Test
    fun editorRefusesAnUnreadableAmountWithoutCallingTheApi() = runBlocking {
        val model = TermsEditorModel(null, FakeService(fixture()))
        model.mine = "Ana"
        model.amount = "1.5.0"
        assertNull(model.save())
        assertTrue(model.state.value.amountInvalid)
        model.amount = "150,00"
        assertEquals(15000L, model.terms()?.amountCents)
        assertEquals("Ana", model.terms()?.creatorName)
    }
}
