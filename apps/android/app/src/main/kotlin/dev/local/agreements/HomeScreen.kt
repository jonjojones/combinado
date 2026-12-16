package dev.local.agreements

import android.os.Build
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.LargeTopAppBar
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.dynamicDarkColorScheme
import androidx.compose.material3.dynamicLightColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp

/** Follows the system: dark mode, and wallpaper colors on Android 12 and later. */
@Composable
fun AppTheme(content: @Composable () -> Unit) {
    val dark = isSystemInDarkTheme()
    val colors = when {
        Build.VERSION.SDK_INT >= Build.VERSION_CODES.S ->
            LocalContext.current.let { if (dark) dynamicDarkColorScheme(it) else dynamicLightColorScheme(it) }
        dark -> darkColorScheme(primary = Color(0xFF7ED3B0))
        else -> lightColorScheme(primary = Color(0xFF14684A))
    }
    MaterialTheme(colorScheme = colors, content = content)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HomeScreen(title: String, copy: Copy, state: HealthState, onRetry: () -> Unit, account: @Composable () -> Unit) {
    Scaffold(topBar = { LargeTopAppBar(title = { Text(title) }) }) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(24.dp),
        ) {
            Text(copy.text(Copy.Key.Tagline), style = MaterialTheme.typography.bodyLarge)
            account()
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(
                        copy.text(Copy.Key.HealthTitle),
                        style = MaterialTheme.typography.titleSmall,
                        modifier = Modifier.semantics { heading() },
                    )
                    if (state == HealthState.Loading) CircularProgressIndicator()
                    Text(
                        copy.text(state.copyKey()),
                        style = MaterialTheme.typography.bodyLarge,
                        modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                    )
                    val version = when (state) {
                        is HealthState.Ok -> state.version
                        is HealthState.Degraded -> state.version
                        else -> null
                    }
                    if (version != null) {
                        Text(
                            copy.text(Copy.Key.HealthVersion, mapOf("version" to version)),
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    if (state is HealthState.Degraded || state == HealthState.Unreachable) {
                        OutlinedButton(onClick = onRetry) { Text(copy.text(Copy.Key.HealthRetry)) }
                    }
                }
            }
        }
    }
}

private fun HealthState.copyKey(): Copy.Key =
    when (this) {
        HealthState.Loading -> Copy.Key.HealthLoading
        is HealthState.Ok -> Copy.Key.HealthOk
        is HealthState.Degraded -> Copy.Key.HealthDegraded
        HealthState.Unreachable -> Copy.Key.HealthUnreachable
    }
