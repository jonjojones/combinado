package dev.local.agreements

import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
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

    @Test
    fun appShowsLiveHealth() {
        compose.waitUntil(20_000) {
            compose.onAllNodesWithText("Tudo funcionando").fetchSemanticsNodes().isNotEmpty()
        }
        compose.onNodeWithText("Versão 0.1.0").assertExists()
    }
}
