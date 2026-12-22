package dev.local.agreements

import androidx.compose.ui.test.junit4.v2.createEmptyComposeRule
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onFirst
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTextReplacement
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeDown
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.json.JSONObject
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.net.HttpURLConnection
import java.net.URL
import java.util.UUID

/** Needs the local API with test sign-in: make db migrate api-dev */
@RunWith(AndroidJUnit4::class)
class LiveAgreementTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private fun waitForTag(tag: String) = compose.waitUntil(30_000) {
        compose.onAllNodesWithTag(tag).fetchSemanticsNodes().isNotEmpty()
    }

    private fun waitForText(text: String) = compose.waitUntil(30_000) {
        compose.onAllNodesWithText(text).fetchSemanticsNodes().isNotEmpty()
    }

    private fun type(tag: String, text: String) = compose.onNodeWithTag(tag).performScrollTo().performTextReplacement(text)

    private fun tap(tag: String) {
        waitForTag(tag)
        val node = compose.onNodeWithTag(tag)
        try {
            node.performScrollTo()
        } catch (_: AssertionError) {
            // Not in a scrolling column, such as a dialog button.
        }
        node.performClick()
    }

    @Test
    fun createSendAndSeeTheAnswer() {
        val id = UUID.randomUUID().toString().take(8)
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitUntil(30_000) {
                listOf("auth.start", "auth.signOut").any { compose.onAllNodesWithTag(it).fetchSemanticsNodes().isNotEmpty() }
            }
            if (compose.onAllNodesWithTag("auth.signOut").fetchSemanticsNodes().isNotEmpty()) tap("auth.signOut")
            tap("auth.start")
            waitForTag("auth.email")
            type("auth.email", "ana-android-$id@example.com")
            tap("auth.send")
            waitForTag("auth.code")
            type("auth.code", "246810")
            tap("auth.enter")
            waitForText("Você entrou")

            tap("home.new")
            waitForTag("terms.yourName")
            type("terms.yourName", "Ana")
            type("terms.otherName", "Bruno")
            type("terms.what", "Bruno rega as plantas da Ana durante a viagem.")
            type("terms.doneWhen", "As plantas estão vivas na volta.")
            tap("terms.due.no_date")
            tap("terms.review")

            waitForTag("review.email")
            waitForText("Ana e Bruno combinam:")
            val bruno = "bruno-android-$id@example.com"
            type("review.email", bruno)
            tap("accept.adult")
            tap("accept.method")
            tap("review.send")

            waitForTag("invite.share")
            tap("invite.done")
            waitForText("Aguardando a outra pessoa")

            // Bruno proves his email and accepts version 1 through the API.
            val token = apiSignIn(bruno)
            val items = call("GET", "/v1/agreements", token = token).getJSONArray("items")
            val agreementId = items.getJSONObject(0).getString("id")
            val version = call("GET", "/v1/agreements/$agreementId", token = token)
                .getJSONArray("versions").getJSONObject(0).getString("id")
            call(
                "POST",
                "/v1/agreements/$agreementId/versions/$version/accept",
                JSONObject().put("adult_affirmed", true).put("method_affirmed", true),
                token,
            )

            compose.onAllNodesWithTag("agreement.status").onFirst().performScrollTo()
            compose.onRoot().performTouchInput { swipeDown(startY = height * 0.3f, endY = height * 0.9f) } // pull to refresh
            waitForText("Combinado ativo")
        }
    }

    private fun apiSignIn(email: String): String {
        val challenge = call("POST", "/v1/auth/email/challenges", JSONObject().put("email", email))
        val created = call(
            "POST",
            "/v1/auth/email/sessions",
            JSONObject().put("challenge_id", challenge.getString("challenge_id")).put("code", "246810"),
        )
        return created.getString("token")
    }

    private fun call(method: String, path: String, body: JSONObject? = null, token: String? = null): JSONObject {
        val connection = URL(BuildConfig.API_BASE_URL + path).openConnection() as HttpURLConnection
        connection.requestMethod = method
        token?.let { connection.setRequestProperty("Authorization", "Bearer $it") }
        if (body != null) {
            connection.doOutput = true
            connection.setRequestProperty("Content-Type", "application/json")
            connection.outputStream.use { it.write(body.toString().toByteArray()) }
        }
        val status = connection.responseCode
        assertTrue("$method $path: $status", status in 200..299)
        val text = connection.inputStream.bufferedReader().use { it.readText() }
        return if (text.isBlank()) JSONObject() else JSONObject(text)
    }
}
