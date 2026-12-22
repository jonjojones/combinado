package dev.local.agreements

import android.os.Build
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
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
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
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
fun HomeScreen(
    title: String,
    copy: Copy,
    state: HealthState,
    signedOut: Boolean,
    refreshing: Boolean,
    onRefresh: () -> Unit,
    agreements: @Composable () -> Unit,
    account: @Composable () -> Unit,
) {
    Scaffold(topBar = { LargeTopAppBar(title = { Text(title) }) }) { padding ->
        PullToRefreshBox(isRefreshing = refreshing, onRefresh = onRefresh, modifier = Modifier.padding(padding)) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .verticalScroll(rememberScrollState())
                    .padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(24.dp),
            ) {
                Text(copy.text(Copy.Key.Tagline), style = MaterialTheme.typography.bodyLarge)
                if (signedOut) Text(copy.text(Copy.Key.HomeSignedOut), color = MaterialTheme.colorScheme.onSurfaceVariant)
                agreements()
                account()
                // Only trouble is worth a person's attention: a healthy service shows nothing.
                if (state !is HealthState.Ok) HealthCard(copy, state, onRefresh)
            }
        }
    }
}

@Composable
private fun HealthCard(copy: Copy, state: HealthState, onRetry: () -> Unit) {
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
            if (state is HealthState.Degraded) {
                Text(
                    copy.text(Copy.Key.HealthVersion, mapOf("version" to state.version)),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (state is HealthState.Degraded || state == HealthState.Unreachable) {
                OutlinedButton(onClick = onRetry) { Text(copy.text(Copy.Key.HealthRetry)) }
            }
        }
    }
}

@Composable
fun AgreementList(copy: Copy, state: ListState, onNew: () -> Unit, onOpen: (String) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(
            copy.text(Copy.Key.HomeTitle),
            style = MaterialTheme.typography.titleLarge,
            modifier = Modifier.semantics { heading() },
        )
        Button(onClick = onNew, modifier = Modifier.fillMaxWidth().testTag("home.new")) { Text(copy.text(Copy.Key.HomeNew)) }
        state.error?.let {
            Text(copy.text(it.copyKey()), color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
        }
        val items = state.items
        when {
            items == null -> if (state.loading) CircularProgressIndicator()
            items.isEmpty() -> Text(copy.text(Copy.Key.HomeEmpty), color = MaterialTheme.colorScheme.onSurfaceVariant)
            else -> items.forEach { item -> AgreementRow(copy, item) { onOpen(item.id) } }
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
