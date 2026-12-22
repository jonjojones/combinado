package dev.local.agreements

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dev.local.agreements.api.models.Agreement
import dev.local.agreements.api.models.AgreementSummary
import dev.local.agreements.api.models.ReportRequest
import dev.local.agreements.api.models.Role
import dev.local.agreements.api.models.Terms
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

sealed interface Route {
    data class Detail(val id: String) : Route
    data object NewDraft : Route
    data class Edit(val id: String) : Route
    data class Review(val id: String) : Route
}

data class ListState(
    val items: List<AgreementSummary>? = null,
    val error: AgreementError? = null,
    val loading: Boolean = false,
)

class AgreementListModel(private val service: AgreementsService) {
    private val mutableState = MutableStateFlow(ListState())
    val state: StateFlow<ListState> = mutableState.asStateFlow()

    suspend fun refresh() {
        mutableState.update { it.copy(loading = true) }
        mutableState.value = try {
            ListState(items = service.list())
        } catch (f: AgreementFailure) {
            mutableState.value.copy(error = f.error, loading = false)
        }
    }

    fun forget() {
        mutableState.value = ListState()
    }
}

data class DetailState(
    val agreement: Agreement? = null,
    val error: AgreementError? = null,
    val busy: Boolean = false,
    val notice: Copy.Key? = null,
    /** A new share link. Shown once, kept only in memory. */
    val shareLink: String? = null,
) {
    override fun toString() = "DetailState(busy=$busy, error=$error)" // never print terms or the link
}

/** One agreement on screen. Every action answers with the agreement as the server now has it. */
class AgreementModel(val id: String, private val service: AgreementsService) {
    private val mutableState = MutableStateFlow(DetailState())
    val state: StateFlow<DetailState> = mutableState.asStateFlow()

    // Kept in memory only, like the sign-in fields.
    var inviteeEmail by mutableStateOf("")
    var adult by mutableStateOf(false)
    var method by mutableStateOf(false)

    suspend fun load() = perform { service.get(id) }

    suspend fun accept(version: String) = perform { service.accept(id, version, adult, method) }.also { if (it) clearAffirmations() }

    suspend fun decline(version: String) = perform { service.decline(id, version) }

    suspend fun withdraw(version: String) = perform { service.withdraw(id, version) }

    suspend fun startChange() = perform { service.startDraft(id) }

    suspend fun send(version: String): Boolean {
        val email = inviteeEmail.trim().ifEmpty { null }
        var link: String? = null
        val sent = perform {
            val result = service.send(id, version, adult, method, email)
            link = result.link
            result.agreement
        }
        if (sent) {
            mutableState.update { it.copy(shareLink = link) }
            inviteeEmail = ""
            clearAffirmations()
        }
        return sent
    }

    suspend fun renewLink() = act {
        val link = service.renewLink(id)
        mutableState.update { it.copy(shareLink = link) }
    }

    suspend fun block(on: Boolean) = act {
        service.block(id, on)
        val agreement = service.get(id)
        mutableState.update { it.copy(agreement = agreement) }
    }

    suspend fun report(reason: ReportRequest.Reason) = act {
        service.report(id, reason)
        mutableState.update { it.copy(notice = Copy.Key.ReportDone) }
    }

    fun linkShown() = mutableState.update { it.copy(shareLink = null) }

    private fun clearAffirmations() {
        adult = false
        method = false
    }

    private suspend fun perform(work: suspend () -> Agreement): Boolean = act {
        val agreement = work()
        mutableState.update { it.copy(agreement = agreement) }
    }

    private suspend fun act(work: suspend () -> Unit): Boolean {
        if (mutableState.value.busy) return false
        mutableState.update { it.copy(busy = true) }
        return try {
            work()
            mutableState.update { it.copy(error = null) }
            true
        } catch (f: AgreementFailure) {
            mutableState.update { it.copy(error = f.error) }
            false
        } finally {
            mutableState.update { it.copy(busy = false) }
        }
    }
}

data class EditorState(
    val loaded: Boolean = false,
    val role: Role = Role.creator,
    val versionId: String = "",
    val isChange: Boolean = false,
    val busy: Boolean = false,
    val error: AgreementError? = null,
    val amountInvalid: Boolean = false,
)

/** Writes a new agreement ([existingId] null) or edits the caller's draft of one. */
class TermsEditorModel(val existingId: String?, private val service: AgreementsService) {
    private val mutableState = MutableStateFlow(EditorState(loaded = existingId == null))
    val state: StateFlow<EditorState> = mutableState.asStateFlow()

    var mine by mutableStateOf("")
    var theirs by mutableStateOf("")
    var what by mutableStateOf("")
    var doneWhen by mutableStateOf("")
    var due by mutableStateOf("")
    var dueDate by mutableStateOf("")
    var amount by mutableStateOf("")

    suspend fun load() {
        if (mutableState.value.loaded || existingId == null) return
        try {
            val agreement = service.get(existingId)
            val draft = agreement.myDraft
            val terms = draft?.terms ?: throw AgreementFailure(AgreementError(AgreementError.Kind.Conflict))
            fill(agreement.role, terms)
            mutableState.update {
                it.copy(loaded = true, role = agreement.role, versionId = draft.id, isChange = draft.baseId != null, error = null)
            }
        } catch (f: AgreementFailure) {
            mutableState.update { it.copy(error = f.error) }
        }
    }

    private fun fill(role: Role, t: Terms) {
        mine = t.nameOf(role)
        theirs = t.otherNameFor(role)
        what = t.what
        doneWhen = t.doneWhen
        due = t.due
        dueDate = t.dueDate
        amount = Money.field(t.amountCents)
    }

    /** The form as terms, or null when the amount cannot be read. */
    fun terms(): Terms? {
        val cents = Money.cents(amount) ?: return null
        val creator = mutableState.value.role == Role.creator
        return Terms(
            creatorName = if (creator) mine else theirs,
            inviteeName = if (creator) theirs else mine,
            what = what,
            doneWhen = doneWhen,
            due = due,
            dueDate = if (due == "date") dueDate else "",
            amountCents = cents,
            currency = if (cents > 0) "BRL" else "",
        )
    }

    /** Saves the draft and answers with the agreement's id, or null on failure. */
    suspend fun save(): String? {
        if (mutableState.value.busy) return null
        val terms = terms()
        if (terms == null) {
            mutableState.update { it.copy(amountInvalid = true) }
            return null
        }
        mutableState.update { it.copy(amountInvalid = false, busy = true) }
        return try {
            val saved = if (existingId == null) {
                service.create(terms)
            } else {
                service.edit(existingId, mutableState.value.versionId, terms)
            }
            mutableState.update { it.copy(error = null) }
            saved.id
        } catch (f: AgreementFailure) {
            mutableState.update { it.copy(error = f.error) }
            null
        } finally {
            mutableState.update { it.copy(busy = false) }
        }
    }
}

/** A screen and the state it keeps while it is on the back stack. */
class Screen(val route: Route, val model: Any)

/** The agreement screens' back stack. It lives in memory: nothing here is saved to disk. */
class AgreementsViewModel(private val service: AgreementsService) : ViewModel() {
    val list = AgreementListModel(service)
    val stack = mutableStateListOf<Screen>()

    fun refreshList() {
        viewModelScope.launch { list.refresh() }
    }

    fun launch(work: suspend () -> Unit) {
        viewModelScope.launch { work() }
    }

    fun open(route: Route) {
        stack.add(screen(route))
    }

    /** Replaces the current screen, so Back skips a finished step. The agreement's state carries over. */
    fun replaceTop(route: Route) {
        val previous = stack.removeLastOrNull()
        val carried = (previous?.model as? AgreementModel)?.takeIf { it.id == route.agreementId() }
        stack.add(if (carried != null && route !is Route.Edit) Screen(route, carried) else screen(route))
    }

    fun back() {
        stack.removeLastOrNull()
        if (stack.isEmpty()) refreshList()
    }

    fun forget() {
        stack.clear()
        list.forget()
    }

    private fun screen(route: Route) = Screen(
        route,
        when (route) {
            is Route.Detail -> AgreementModel(route.id, service)
            is Route.Review -> AgreementModel(route.id, service)
            is Route.Edit -> TermsEditorModel(route.id, service)
            Route.NewDraft -> TermsEditorModel(null, service)
        },
    )

    private fun Route.agreementId() = when (this) {
        is Route.Detail -> id
        is Route.Review -> id
        is Route.Edit -> id
        Route.NewDraft -> null
    }
}
