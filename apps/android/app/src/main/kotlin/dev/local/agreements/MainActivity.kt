package dev.local.agreements

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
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
                if (authState.signingIn) {
                    SignInScreen(copy = copy, state = authState, model = auth)
                } else {
                    HomeScreen(title = title, copy = copy, state = state, onRetry = model::refresh) {
                        AccountCard(copy = copy, state = authState, onStart = auth::begin, onSignOut = auth::signOut)
                    }
                }
            }
        }
    }
}
