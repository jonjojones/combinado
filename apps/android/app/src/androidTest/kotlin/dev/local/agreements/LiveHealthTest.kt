package dev.local.agreements

import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithText
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/** Needs the local API and database: make db migrate api */
@RunWith(AndroidJUnit4::class)
class LiveHealthTest {
    @get:Rule
    val compose = createAndroidComposeRule<MainActivity>()

    /** A healthy service shows no status card: only trouble is worth a person's attention. */
    @Test
    fun healthyAppShowsNoConnectionWarning() {
        compose.waitUntil(20_000) {
            listOf("auth.start", "auth.signOut").any { compose.onAllNodesWithTag(it).fetchSemanticsNodes().isNotEmpty() }
        }
        // The card shows while the first check runs, then goes away once the service answers well.
        compose.waitUntil(20_000) { compose.onAllNodesWithText("Conexão com o servidor").fetchSemanticsNodes().isEmpty() }
        compose.onNodeWithText("Não foi possível conectar").assertDoesNotExist()
    }
}
