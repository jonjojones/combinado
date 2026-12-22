package dev.local.agreements

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val copy = Copy(assets.open("pt-BR.json").bufferedReader().use { it.readText() })
        val title = getString(R.string.app_name)
        val appContext = applicationContext

        setContent {
            AppTheme {
                val model = viewModel { HealthViewModel(ApiHealthChecker(BuildConfig.API_BASE_URL)) }
                val state by model.state.collectAsStateWithLifecycle()
                val auth = viewModel {
                    AuthViewModel(AuthModel(ApiAuthService(BuildConfig.API_BASE_URL), KeystoreSessionStore(appContext)))
                }
                val authState by auth.state.collectAsStateWithLifecycle()
                val agreements = viewModel {
                    AgreementsViewModel(
                        ApiAgreementsService(BuildConfig.API_BASE_URL, BuildConfig.WEB_BASE_URL, KeystoreSessionStore(appContext)),
                    )
                }
                val list by agreements.list.state.collectAsStateWithLifecycle()

                LaunchedEffect(authState.account) {
                    when (authState.account) {
                        AccountState.SignedIn -> agreements.refreshList()
                        AccountState.SignedOut -> agreements.forget()
                        else -> Unit
                    }
                }
                // An ended session shows up first as a refused call; checking it signs the person out.
                LaunchedEffect(list.error) {
                    if (list.error?.kind == AgreementError.Kind.Unauthenticated) auth.refresh()
                }

                val top = agreements.stack.lastOrNull()
                when {
                    authState.signingIn -> SignInScreen(copy = copy, state = authState, model = auth)
                    top != null -> when (val screen = top.model) {
                        is TermsEditorModel -> TermsEditorScreen(copy, screen, agreements)
                        is AgreementModel ->
                            if (top.route is Route.Review) {
                                ReviewScreen(copy, screen, agreements)
                            } else {
                                AgreementScreen(copy, screen, agreements)
                            }
                    }
                    else -> HomeScreen(
                        title = title,
                        copy = copy,
                        state = state,
                        signedOut = authState.account == AccountState.SignedOut,
                        refreshing = list.loading,
                        onRefresh = {
                            model.refresh()
                            auth.refresh()
                            if (authState.account == AccountState.SignedIn) agreements.refreshList()
                        },
                        agreements = {
                            if (authState.account == AccountState.SignedIn) {
                                AgreementList(copy, list, onNew = { agreements.open(Route.NewDraft) }) {
                                    agreements.open(Route.Detail(it))
                                }
                            }
                        },
                    ) {
                        AccountCard(copy = copy, state = authState, onStart = auth::begin, onSignOut = auth::signOut)
                    }
                }
            }
        }
    }
}
