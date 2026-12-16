package dev.local.agreements

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentType
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SignInScreen(copy: Copy, state: AuthState, model: AuthViewModel) {
    BackHandler(onBack = model::cancel)
    Scaffold(
        topBar = {
            TopAppBar(
                title = {},
                navigationIcon = { TextButton(onClick = model::cancel) { Text(copy.text(Copy.Key.AuthCancel)) } },
            )
        },
    ) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            val pending = state.pending
            Text(
                copy.text(if (pending == null) Copy.Key.AuthEmailTitle else Copy.Key.AuthCodeTitle),
                style = MaterialTheme.typography.headlineSmall,
                modifier = Modifier.semantics { heading() },
            )
            Text(
                if (pending == null) {
                    copy.text(Copy.Key.AuthEmailBody)
                } else {
                    copy.text(Copy.Key.AuthCodeBody, mapOf("minutes" to pending.minutes.toString()))
                },
            )
            state.error?.let {
                Text(
                    copy.text(it.copyKey()),
                    color = MaterialTheme.colorScheme.error,
                    modifier = Modifier.semantics { liveRegion = LiveRegionMode.Assertive },
                )
            }

            if (pending == null) {
                OutlinedTextField(
                    value = model.email,
                    onValueChange = { model.email = it },
                    label = { Text(copy.text(Copy.Key.AuthEmailLabel)) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, autoCorrectEnabled = false),
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("auth.email")
                        .semantics { contentType = ContentType.EmailAddress },
                )
                Button(
                    onClick = model::send,
                    enabled = !state.busy && model.email.isNotBlank(),
                    modifier = Modifier.fillMaxWidth().testTag("auth.send"),
                ) {
                    Text(copy.text(if (state.busy) Copy.Key.AuthLoading else Copy.Key.AuthEmailSubmit))
                }
                Text(copy.text(Copy.Key.AuthSafety), style = MaterialTheme.typography.bodySmall)
                Text(copy.text(Copy.Key.AuthAdults), style = MaterialTheme.typography.bodySmall)
            } else {
                OutlinedTextField(
                    value = model.code,
                    onValueChange = { model.code = it },
                    label = { Text(copy.text(Copy.Key.AuthCodeLabel)) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, autoCorrectEnabled = false),
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("auth.code")
                        .semantics { contentType = ContentType.SmsOtpCode }, // the platform's one-time-code hint
                )
                Button(
                    onClick = model::enter,
                    enabled = !state.busy && model.code.isNotBlank(),
                    modifier = Modifier.fillMaxWidth().testTag("auth.enter"),
                ) {
                    Text(copy.text(if (state.busy) Copy.Key.AuthLoading else Copy.Key.AuthCodeSubmit))
                }
                TextButton(onClick = model::again, enabled = !state.busy) {
                    Text(copy.text(Copy.Key.AuthCodeAgain))
                }
            }
        }
    }
}

@Composable
fun AccountCard(copy: Copy, state: AuthState, onStart: () -> Unit, onSignOut: () -> Unit) {
    Card(Modifier.fillMaxWidth()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(
                copy.text(Copy.Key.AuthSessionTitle),
                style = MaterialTheme.typography.titleSmall,
                modifier = Modifier.semantics { heading() },
            )
            when (state.account) {
                AccountState.Loading -> CircularProgressIndicator()
                AccountState.SignedOut -> Button(onClick = onStart, modifier = Modifier.testTag("auth.start")) {
                    Text(copy.text(Copy.Key.AuthStart))
                }
                AccountState.SignedIn, AccountState.Unknown -> {
                    val signedIn = state.account == AccountState.SignedIn
                    Text(
                        copy.text(if (signedIn) Copy.Key.AuthSessionSignedIn else Copy.Key.AuthSessionUnknown),
                        style = MaterialTheme.typography.bodyLarge,
                        modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                    )
                    if (signedIn) {
                        Text(copy.text(Copy.Key.AuthSessionChannel), color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    OutlinedButton(onClick = onSignOut, enabled = !state.busy, modifier = Modifier.testTag("auth.signOut")) {
                        Text(copy.text(Copy.Key.AuthSignOut))
                    }
                }
            }
        }
    }
}

private fun AuthError.copyKey(): Copy.Key =
    when (this) {
        AuthError.InvalidEmail -> Copy.Key.AuthErrorInvalidEmail
        AuthError.InvalidCode -> Copy.Key.AuthErrorInvalidCode
        AuthError.TooManyRequests -> Copy.Key.AuthErrorTooManyRequests
        AuthError.Unavailable -> Copy.Key.AuthErrorUnavailable
        AuthError.Connection -> Copy.Key.AuthErrorConnection
        AuthError.Storage -> Copy.Key.AuthErrorStorage
    }
