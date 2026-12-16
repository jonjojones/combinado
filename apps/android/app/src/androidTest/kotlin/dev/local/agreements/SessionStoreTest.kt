package dev.local.agreements

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.util.UUID

@RunWith(AndroidJUnit4::class)
class SessionStoreTest {
    @Test
    fun tokenIsEncryptedAndRoundTrips() = runBlocking {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val name = "test-${UUID.randomUUID()}"
        val store = KeystoreSessionStore(context, name)
        assertNull(store.read())
        store.save("token-one")
        store.save("token-two")
        assertEquals("token-two", store.read())
        assertFalse(File(context.noBackupFilesDir, name).readBytes().decodeToString().contains("token-two"))
        store.clear()
        assertNull(store.read())
    }
}
