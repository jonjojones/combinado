package dev.local.agreements

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class HealthViewModel(private val checker: HealthChecker) : ViewModel() {
    private val mutableState = MutableStateFlow<HealthState>(HealthState.Loading)
    val state: StateFlow<HealthState> = mutableState.asStateFlow()

    init {
        refresh()
    }

    fun refresh() {
        mutableState.value = HealthState.Loading
        viewModelScope.launch { mutableState.value = checker.check() }
    }
}
