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

        setContent {
            AppTheme {
                val model = viewModel { HealthViewModel(ApiHealthChecker(BuildConfig.API_BASE_URL)) }
                val state by model.state.collectAsStateWithLifecycle()
                HomeScreen(title = title, copy = copy, state = state, onRetry = model::refresh)
            }
        }
    }
}
