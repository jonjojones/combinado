package dev.local.agreements

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.launch

class AuthViewModel(private val model: AuthModel) : ViewModel() {
    val state = model.state

    // Kept in memory only: saved instance state would write the email and code to disk.
    var email by mutableStateOf("")
    var code by mutableStateOf("")

    init {
        viewModelScope.launch { model.refresh() }
    }

    fun refresh() {
        viewModelScope.launch { model.refresh() }
    }

    fun begin() {
        email = ""
        code = ""
        model.beginSignIn()
    }

    fun cancel() {
        email = ""
        code = ""
        model.cancelSignIn()
    }

    fun again() {
        code = ""
        model.askForAnotherCode()
    }

    fun send() {
        viewModelScope.launch { model.sendCode(email) }
    }

    fun enter() {
        viewModelScope.launch {
            model.enterCode(code)
            if (!state.value.signingIn) {
                email = ""
                code = ""
            }
        }
    }

    fun signOut() {
        viewModelScope.launch { model.signOut() }
    }
}
