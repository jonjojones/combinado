package dev.local.agreements

import androidx.compose.ui.test.junit4.v2.createEmptyComposeRule
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextReplacement
import androidx.test.core.app.ActivityScenario
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import java.util.UUID

/** Needs the local API with test sign-in: make db migrate api-dev */
@RunWith(AndroidJUnit4::class)
class LiveSignInTest {
    @get:Rule
    val compose = createEmptyComposeRule()

    private fun waitForTag(tag: String) = compose.waitUntil(30_000) {
        compose.onAllNodesWithTag(tag).fetchSemanticsNodes().isNotEmpty()
    }

    private fun waitForText(text: String) = compose.waitUntil(30_000) {
        compose.onAllNodesWithText(text).fetchSemanticsNodes().isNotEmpty()
    }

    @Test
    fun signInPersistsUntilSignOut() {
        ActivityScenario.launch(MainActivity::class.java).use {
            compose.waitUntil(30_000) {
                listOf("auth.start", "auth.signOut").any { compose.onAllNodesWithTag(it).fetchSemanticsNodes().isNotEmpty() }
            }
            if (compose.onAllNodesWithTag("auth.signOut").fetchSemanticsNodes().isNotEmpty()) {
                compose.onNodeWithTag("auth.signOut").performClick() // left over from an interrupted run
            }
            waitForTag("auth.start")
            compose.onNodeWithTag("auth.start").performClick()
            waitForTag("auth.email")
            compose.onNodeWithTag("auth.email").performTextReplacement("android-${UUID.randomUUID()}@example.com")
            compose.onNodeWithTag("auth.send").performClick()

            waitForTag("auth.code")
            compose.onNodeWithTag("auth.code").performTextReplacement("000000")
            compose.onNodeWithTag("auth.enter").performClick()
            waitForText("Código incorreto ou vencido. Confira ou peça outro.")
            compose.onNodeWithTag("auth.code").performTextReplacement("246 810")
            compose.onNodeWithTag("auth.enter").performClick()
            waitForText("Você entrou")
        }
        // A new activity has a new view model, so this can only come from the Keystore-backed store.
        ActivityScenario.launch(MainActivity::class.java).use {
            waitForText("Você entrou")
            compose.onNodeWithTag("auth.signOut").performClick()
            waitForTag("auth.start")
        }
        ActivityScenario.launch(MainActivity::class.java).use { waitForTag("auth.start") }
    }
}
