package dev.local.agreements

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.PersistableBundle
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentType
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import dev.local.agreements.api.models.Agreement
import dev.local.agreements.api.models.AgreementState
import dev.local.agreements.api.models.AgreementSummary
import dev.local.agreements.api.models.ReportRequest
import dev.local.agreements.api.models.Role
import dev.local.agreements.api.models.Terms
import dev.local.agreements.api.models.Version
import androidx.compose.ui.semantics.Role as SemanticsRole

// region Shared pieces

@Composable
fun StatusBadge(copy: Copy, status: DisplayStatus) {
    val color = MaterialTheme.colorScheme.primary
    Surface(
        shape = RoundedCornerShape(50),
        color = if (status.strong) color else Color.Transparent,
        contentColor = if (status.strong) MaterialTheme.colorScheme.onPrimary else color,
        border = BorderStroke(1.dp, color),
        modifier = Modifier.testTag("agreement.status"),
    ) {
        Text(
            copy.text(status.copyKey()),
            style = MaterialTheme.typography.labelLarge,
            modifier = Modifier.padding(horizontal = 10.dp, vertical = 3.dp),
        )
    }
}

@Composable
fun AgreementRow(copy: Copy, item: AgreementSummary, onOpen: () -> Unit) {
    Card(onClick = onOpen, modifier = Modifier.fillMaxWidth().semantics(mergeDescendants = true) {}) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(
                item.title.ifEmpty { copy.text(Copy.Key.ListUntitled) },
                style = MaterialTheme.typography.titleMedium,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            if (item.otherName.isNotEmpty()) {
                Text(copy.text(Copy.Key.ListWith, mapOf("name" to item.otherName)), color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Row(verticalAlignment = Alignment.CenterVertically) {
                StatusBadge(copy, item.status)
                Text(
                    copy.text(Copy.Key.ListUpdated, mapOf("date" to CalendarDate.day(item.updatedAt))),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.weight(1f).padding(start = 12.dp),
                )
            }
        }
    }
}

/** The terms in plain language: the same words both people review. */
@Composable
fun TermsSummary(copy: Copy, terms: Terms) {
    fun or(s: String) = s.ifEmpty { "—" }
    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier.semantics(mergeDescendants = true) {}.testTag("agreement.summary"),
    ) {
        Text(copy.text(Copy.Key.ReviewParties, mapOf("creator" to or(terms.creatorName), "invitee" to or(terms.inviteeName))))
        val bar = MaterialTheme.colorScheme.primary
        Text(
            or(terms.what),
            style = MaterialTheme.typography.bodyLarge,
            modifier = Modifier
                .drawBehind { drawRect(bar, size = Size(3.dp.toPx(), size.height)) }
                .padding(start = 12.dp),
        )
        Text(
            if (terms.due == "date") {
                copy.text(Copy.Key.ReviewDueDate, mapOf("date" to CalendarDate.text(terms.dueDate)))
            } else {
                copy.text(Copy.Key.ReviewDueNone)
            },
        )
        if (terms.amountCents > 0) Text(copy.text(Copy.Key.ReviewAmount, mapOf("amount" to Money.text(terms.amountCents))))
        if (terms.doneWhen.isNotEmpty()) Text(copy.text(Copy.Key.ReviewDoneWhen, mapOf("text" to terms.doneWhen)))
    }
}

@Composable
fun ChangesList(copy: Copy, before: Terms, after: Terms, role: Role) {
    val list = changes(before, after, role)
    if (list.isEmpty()) {
        Text(copy.text(Copy.Key.ChangeNone))
        return
    }
    list.forEach { change ->
        Column(Modifier.semantics(mergeDescendants = true) {}, verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(copy.text(change.label), style = MaterialTheme.typography.titleSmall)
            Text(
                "${copy.text(Copy.Key.ChangeBefore)}: ${change.before.ifEmpty { "—" }}",
                textDecoration = TextDecoration.LineThrough,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Text("${copy.text(Copy.Key.ChangeAfter)}: ${change.after.ifEmpty { "—" }}", fontWeight = FontWeight.SemiBold)
        }
    }
}

@Composable
private fun SwitchRow(text: String, checked: Boolean, tag: String, onChange: (Boolean) -> Unit) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .toggleable(value = checked, role = SemanticsRole.Switch, onValueChange = onChange)
            .testTag(tag)
            .padding(vertical = 4.dp),
    ) {
        Text(text, modifier = Modifier.weight(1f).padding(end = 12.dp))
        Switch(checked = checked, onCheckedChange = null)
    }
}

/** The two affirmations a person makes when accepting. Their texts are versioned by the API. */
@Composable
fun Affirmations(copy: Copy, model: AgreementModel) {
    SwitchRow(copy.text(Copy.Key.AcceptAdult), model.adult, "accept.adult") { model.adult = it }
    SwitchRow(copy.text(Copy.Key.AcceptMethod), model.method, "accept.method") { model.method = it }
}

@Composable
fun ProblemText(copy: Copy, error: AgreementError?) {
    if (error == null) return
    Text(
        copy.text(error.copyKey()),
        color = MaterialTheme.colorScheme.error,
        fontWeight = FontWeight.SemiBold,
        modifier = Modifier.testTag("agreement.error").semantics { liveRegion = LiveRegionMode.Assertive },
    )
}

@Composable
private fun Section(title: String? = null, footer: String? = null, content: @Composable ColumnScope.() -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        if (title != null) {
            Text(
                title,
                style = MaterialTheme.typography.titleSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.semantics { heading() },
            )
        }
        Card(Modifier.fillMaxWidth()) {
            Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp), content = content)
        }
        if (footer != null) {
            Text(footer, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun AgreementScaffold(
    copy: Copy,
    title: String,
    onBack: () -> Unit,
    onRefresh: (() -> Unit)? = null,
    refreshing: Boolean = false,
    content: @Composable ColumnScope.() -> Unit,
) {
    BackHandler(onBack = onBack)
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(title, maxLines = 1, overflow = TextOverflow.Ellipsis) },
                navigationIcon = {
                    TextButton(onClick = onBack, modifier = Modifier.testTag("common.back")) { Text(copy.text(Copy.Key.CommonBack)) }
                },
            )
        },
    ) { padding ->
        val column = @Composable {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .imePadding()
                    .verticalScroll(rememberScrollState())
                    .padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(20.dp),
                content = content,
            )
        }
        if (onRefresh != null) {
            PullToRefreshBox(isRefreshing = refreshing, onRefresh = onRefresh, modifier = Modifier.padding(padding)) { column() }
        } else {
            Column(Modifier.padding(padding)) { column() }
        }
    }
}

// endregion

// region Editing

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TermsEditorScreen(copy: Copy, model: TermsEditorModel, vm: AgreementsViewModel) {
    val state by model.state.collectAsStateWithLifecycle()
    LaunchedEffect(model) { model.load() }
    var picking by remember { mutableStateOf(false) }
    val title = when {
        model.existingId == null -> Copy.Key.TermsNewTitle
        state.isChange -> Copy.Key.TermsChangeTitle
        else -> Copy.Key.TermsEditTitle
    }

    fun save(review: Boolean) = vm.launch {
        val id = model.save() ?: return@launch
        when {
            review -> vm.replaceTop(Route.Review(id))
            model.existingId == null -> vm.replaceTop(Route.Detail(id))
            else -> vm.back()
        }
    }

    fun problems(vararg fields: String, mineIsCreator: Boolean? = null): List<Copy.Key> {
        val error = state.error ?: return emptyList()
        if (error.kind != AgreementError.Kind.InvalidTerms) return emptyList()
        return error.fields.filter { p ->
            p.field in fields && (mineIsCreator == null || (state.role == Role.creator) == ((p.field == "creator_name") == mineIsCreator))
        }.map { it.problem.copyKey() }
    }

    @Composable
    fun Problems(keys: List<Copy.Key>) = keys.forEach {
        Text(copy.text(it), color = MaterialTheme.colorScheme.error, fontWeight = FontWeight.SemiBold)
    }

    AgreementScaffold(copy, copy.text(title), onBack = vm::back) {
        if (state.isChange) Text(copy.text(Copy.Key.ChangeExplain))
        ProblemText(copy, state.error)
        if (!state.loaded) {
            if (state.error == null) CircularProgressIndicator()
            return@AgreementScaffold
        }
        Section {
            OutlinedTextField(
                value = model.mine,
                onValueChange = { model.mine = it },
                label = { Text(copy.text(Copy.Key.TermsYourName)) },
                singleLine = true,
                modifier = Modifier.fillMaxWidth().testTag("terms.yourName").semantics { contentType = ContentType.PersonFullName },
            )
            Problems(problems("creator_name", "invitee_name", mineIsCreator = true))
            OutlinedTextField(
                value = model.theirs,
                onValueChange = { model.theirs = it },
                label = { Text(copy.text(Copy.Key.TermsOtherName)) },
                singleLine = true,
                modifier = Modifier.fillMaxWidth().testTag("terms.otherName"),
            )
            Problems(problems("creator_name", "invitee_name", mineIsCreator = false))
        }
        Section(footer = copy.text(Copy.Key.TermsWhatHint)) {
            OutlinedTextField(
                value = model.what,
                onValueChange = { model.what = it },
                label = { Text(copy.text(Copy.Key.TermsWhat)) },
                minLines = 3,
                maxLines = 8,
                modifier = Modifier.fillMaxWidth().testTag("terms.what"),
            )
            Problems(problems("what"))
        }
        Section(footer = copy.text(Copy.Key.TermsDoneWhenHint)) {
            OutlinedTextField(
                value = model.doneWhen,
                onValueChange = { model.doneWhen = it },
                label = { Text(copy.text(Copy.Key.TermsDoneWhen)) },
                minLines = 2,
                maxLines = 4,
                modifier = Modifier.fillMaxWidth().testTag("terms.doneWhen"),
            )
            Problems(problems("done_when"))
        }
        Section(title = copy.text(Copy.Key.TermsDue)) {
            Column(Modifier.selectableGroup()) {
                listOf("date" to Copy.Key.TermsDueDate, "no_date" to Copy.Key.TermsDueNone).forEach { (value, key) ->
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        modifier = Modifier
                            .fillMaxWidth()
                            .selectable(selected = model.due == value, role = SemanticsRole.RadioButton) { model.due = value }
                            .testTag("terms.due.$value")
                            .padding(vertical = 4.dp),
                    ) {
                        RadioButton(selected = model.due == value, onClick = null)
                        Text(copy.text(key), modifier = Modifier.padding(start = 12.dp))
                    }
                }
            }
            if (model.due == "date") {
                OutlinedButton(onClick = { picking = true }, modifier = Modifier.testTag("terms.dueDate")) {
                    Text(
                        copy.text(Copy.Key.TermsDueDateLabel) + ": " +
                            (CalendarDate.parse(model.dueDate)?.let { CalendarDate.text(model.dueDate) } ?: "—"),
                    )
                }
            }
            Problems(problems("due", "due_date"))
        }
        Section(footer = copy.text(Copy.Key.TermsAmountHint)) {
            OutlinedTextField(
                value = model.amount,
                onValueChange = { model.amount = it },
                label = { Text(copy.text(Copy.Key.TermsAmount)) },
                placeholder = { Text("0,00") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                modifier = Modifier.fillMaxWidth().testTag("terms.amount"),
            )
            if (state.amountInvalid) {
                Text(copy.text(Copy.Key.TermsErrorAmount), color = MaterialTheme.colorScheme.error, fontWeight = FontWeight.SemiBold)
            }
            Problems(problems("amount_cents", "currency"))
        }
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(
                onClick = { save(review = true) },
                enabled = !state.busy,
                modifier = Modifier.fillMaxWidth().testTag("terms.review"),
            ) { Text(copy.text(Copy.Key.TermsReview)) }
            OutlinedButton(
                onClick = { save(review = false) },
                enabled = !state.busy,
                modifier = Modifier.fillMaxWidth().testTag("terms.save"),
            ) { Text(copy.text(Copy.Key.TermsSave)) }
            Text(copy.text(Copy.Key.TermsPrivate), style = MaterialTheme.typography.bodySmall)
        }
    }

    if (picking) {
        val picker = rememberDatePickerState(initialSelectedDateMillis = CalendarDate.toPicker(model.dueDate))
        DatePickerDialog(
            onDismissRequest = { picking = false },
            confirmButton = {
                TextButton(onClick = {
                    picker.selectedDateMillis?.let { model.dueDate = CalendarDate.fromPicker(it) }
                    picking = false
                }) { Text(copy.text(Copy.Key.CommonConfirm)) }
            },
            dismissButton = { TextButton(onClick = { picking = false }) { Text(copy.text(Copy.Key.CommonCancel)) } },
        ) { DatePicker(state = picker) }
    }
}

// endregion

// region Review and send

@Composable
fun ReviewScreen(copy: Copy, model: AgreementModel, vm: AgreementsViewModel) {
    val state by model.state.collectAsStateWithLifecycle()
    LaunchedEffect(model) { model.load() }
    AgreementScaffold(copy, copy.text(Copy.Key.ReviewTitle), onBack = vm::back) {
        val a = state.agreement
        val draft = a?.myDraft
        val terms = draft?.terms
        ProblemText(copy, state.error)
        if (a == null || draft == null || terms == null) {
            if (state.agreement == null && state.error == null) CircularProgressIndicator()
            return@AgreementScaffold
        }
        state.error?.takeIf { it.kind == AgreementError.Kind.InvalidTerms }?.fields?.forEach { p ->
            Text("${copy.text(fieldLabel(p.field, a.role))}: ${copy.text(p.problem.copyKey())}", color = MaterialTheme.colorScheme.error)
        }
        Section(title = copy.text(Copy.Key.DetailTerms)) { TermsSummary(copy, terms) }
        val base = draft.baseId?.let { id -> a.versions.firstOrNull { it.id == id }?.terms }
        if (base != null) Section(title = copy.text(Copy.Key.ChangeTitle)) { ChangesList(copy, base, terms, a.role) }
        if (a.role == Role.creator && !a.inviteeJoined) {
            Section(
                title = copy.text(Copy.Key.ReviewInviteeEmail, mapOf("name" to terms.otherNameFor(a.role).ifEmpty { "—" })),
                footer = copy.text(if (a.everSent) Copy.Key.ReviewInviteeEmailKept else Copy.Key.ReviewInviteeEmailHint),
            ) {
                OutlinedTextField(
                    value = model.inviteeEmail,
                    onValueChange = { model.inviteeEmail = it },
                    label = { Text(copy.text(Copy.Key.AuthEmailLabel)) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, autoCorrectEnabled = false),
                    modifier = Modifier.fillMaxWidth().testTag("review.email"),
                )
            }
        }
        Section(footer = copy.text(Copy.Key.ReviewBinding)) { Affirmations(copy, model) }
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(
                onClick = { vm.launch { if (model.send(draft.id)) vm.replaceTop(Route.Detail(model.id)) } },
                enabled = !state.busy && model.adult && model.method,
                modifier = Modifier.fillMaxWidth().testTag("review.send"),
            ) { Text(copy.text(Copy.Key.ReviewSend)) }
            OutlinedButton(onClick = { vm.replaceTop(Route.Edit(model.id)) }, modifier = Modifier.fillMaxWidth()) {
                Text(copy.text(Copy.Key.ReviewEdit))
            }
        }
    }
}

// endregion

// region One agreement

@Composable
fun AgreementScreen(copy: Copy, model: AgreementModel, vm: AgreementsViewModel) {
    val state by model.state.collectAsStateWithLifecycle()
    LaunchedEffect(model) { model.load() }
    var confirmDecline by remember { mutableStateOf(false) }
    var choosingReason by remember { mutableStateOf(false) }
    val a = state.agreement

    AgreementScaffold(
        copy,
        a?.title(copy).orEmpty(),
        onBack = vm::back,
        onRefresh = { vm.launch { model.load() } },
        refreshing = state.busy && a != null,
    ) {
        if (a == null) {
            ProblemText(copy, state.error)
            if (state.error == null) CircularProgressIndicator()
            return@AgreementScaffold
        }
        val other = (a.shown?.terms ?: a.myDraft?.terms)?.otherNameFor(a.role).orEmpty()
        val who = { role: Role -> if (role == a.role) copy.text(Copy.Key.DetailYou) else other.ifEmpty { "—" } }

        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            StatusBadge(copy, a.status)
            ProblemText(copy, state.error)
            state.notice?.let { Text(copy.text(it), modifier = Modifier.testTag("agreement.notice")) }
        }

        DraftSection(copy, a, vm)
        OfferSection(copy, a, model, state.busy, who, vm) { confirmDecline = true }

        a.current?.let { current ->
            current.terms?.let { terms ->
                Section(title = copy.text(Copy.Key.DetailCurrent) + " · " + copy.text(Copy.Key.DetailVersion, mapOf("number" to "${current.number}"))) {
                    TermsSummary(copy, terms)
                    Accepted(copy, current, who)
                }
            }
        }

        if (!a.closed && a.state != AgreementState.draft) {
            Section(footer = copy.text(Copy.Key.ChangeExplain)) {
                if (a.myDraft != null) {
                    TextButton(onClick = { vm.open(Route.Edit(a.id)) }) { Text(copy.text(Copy.Key.ChangeContinue)) }
                } else {
                    TextButton(
                        onClick = { vm.launch { if (model.startChange()) vm.open(Route.Edit(a.id)) } },
                        enabled = !state.busy,
                        modifier = Modifier.testTag("agreement.change"),
                    ) { Text(copy.text(Copy.Key.ChangeStart)) }
                }
            }
        }

        if (a.closed) {
            Section {
                Text(copy.text(Copy.Key.DetailClosed))
                a.shown?.terms?.let { TermsSummary(copy, it) } ?: Text(copy.text(Copy.Key.DetailUnavailable))
            }
        }

        if (a.events.isNotEmpty()) {
            Section(title = copy.text(Copy.Key.DetailHistory)) {
                a.events.reversed().forEachIndexed { index, e ->
                    if (index > 0) HorizontalDivider()
                    val number = a.versions.firstOrNull { it.id == e.versionId }?.number?.toString().orEmpty()
                    val actor = e.actor?.let(who)?.replaceFirstChar { it.uppercase() }.orEmpty()
                    Column(Modifier.semantics(mergeDescendants = true) {}) {
                        Text(copy.text(copyKeyOf("event.${e.type.value}") ?: Copy.Key.EventOther, mapOf("actor" to actor, "number" to number)))
                        Text(CalendarDate.moment(e.at), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }

        Section(title = copy.text(Copy.Key.SafetyTitle)) {
            if (a.role == Role.invitee) {
                if (a.blocked) {
                    Text(copy.text(Copy.Key.BlockDone))
                    TextButton(onClick = { vm.launch { model.block(false) } }, enabled = !state.busy) { Text(copy.text(Copy.Key.UnblockSubmit)) }
                } else {
                    TextButton(
                        onClick = { vm.launch { model.block(true) } },
                        enabled = !state.busy,
                        colors = ButtonDefaults.textButtonColors(contentColor = MaterialTheme.colorScheme.error),
                        modifier = Modifier.testTag("agreement.block"),
                    ) { Text(copy.text(Copy.Key.BlockSubmit)) }
                    Text(copy.text(Copy.Key.BlockBody), style = MaterialTheme.typography.bodySmall)
                }
            }
            TextButton(onClick = { choosingReason = true }, enabled = !state.busy, modifier = Modifier.testTag("agreement.report")) {
                Text(copy.text(Copy.Key.ReportTitle))
            }
        }
    }

    val open = a?.offer
    if (confirmDecline && open != null) {
        AlertDialog(
            onDismissRequest = { confirmDecline = false },
            text = { Text(copy.text(Copy.Key.DeclineBody)) },
            confirmButton = {
                TextButton(
                    onClick = {
                        confirmDecline = false
                        vm.launch { model.decline(open.id) }
                    },
                    colors = ButtonDefaults.textButtonColors(contentColor = MaterialTheme.colorScheme.error),
                    modifier = Modifier.testTag("decline.confirm"),
                ) { Text(copy.text(Copy.Key.DeclineSubmit)) }
            },
            dismissButton = { TextButton(onClick = { confirmDecline = false }) { Text(copy.text(Copy.Key.CommonCancel)) } },
        )
    }
    if (choosingReason) {
        AlertDialog(
            onDismissRequest = { choosingReason = false },
            title = { Text(copy.text(Copy.Key.ReportTitle)) },
            text = {
                Column {
                    Text(copy.text(Copy.Key.ReportBody))
                    ReportRequest.Reason.entries.forEach { reason ->
                        TextButton(
                            onClick = {
                                choosingReason = false
                                vm.launch { model.report(reason) }
                            },
                            modifier = Modifier.testTag("report.${reason.value}"),
                        ) { Text(copy.text(copyKeyOf("report.reason.${reason.value}") ?: Copy.Key.ReportReasonOther)) }
                    }
                }
            },
            confirmButton = {},
            dismissButton = { TextButton(onClick = { choosingReason = false }) { Text(copy.text(Copy.Key.CommonCancel)) } },
        )
    }
    state.shareLink?.let { link ->
        ShareLinkDialog(
            copy,
            link = link,
            name = a?.shown?.terms?.inviteeName.orEmpty(),
            expires = a?.offer?.expiresAt?.let(CalendarDate::day),
            onDone = model::linkShown,
        )
    }
}

@Composable
private fun DraftSection(copy: Copy, a: Agreement, vm: AgreementsViewModel) {
    val terms = a.myDraft?.terms
    if (a.state != AgreementState.draft || terms == null) return
    Section(title = copy.text(Copy.Key.DetailDraft), footer = copy.text(Copy.Key.TermsPrivate)) {
        TermsSummary(copy, terms)
        Button(onClick = { vm.open(Route.Review(a.id)) }, modifier = Modifier.testTag("agreement.review")) {
            Text(copy.text(Copy.Key.TermsReview))
        }
        OutlinedButton(onClick = { vm.open(Route.Edit(a.id)) }) { Text(copy.text(Copy.Key.TermsEditTitle)) }
    }
}

@Composable
private fun OfferSection(
    copy: Copy,
    a: Agreement,
    model: AgreementModel,
    busy: Boolean,
    who: (Role) -> String,
    vm: AgreementsViewModel,
    onDecline: () -> Unit,
) {
    val open = a.offer ?: return
    val terms = open.terms ?: return
    Section(title = copy.text(Copy.Key.DetailOffer) + " · " + copy.text(Copy.Key.DetailVersion, mapOf("number" to "${open.number}"))) {
        val current = a.current
        val base = current?.terms
        if (base != null && open.baseId == current.id) {
            ChangesList(copy, base, terms, a.role)
            Text(copy.text(Copy.Key.ChangeExplain), color = MaterialTheme.colorScheme.onSurfaceVariant)
        } else {
            TermsSummary(copy, terms)
        }
        Accepted(copy, open, who)
        if (a.needsResponse) {
            Text(copy.text(Copy.Key.AcceptTitle), style = MaterialTheme.typography.titleSmall)
            Affirmations(copy, model)
            Button(
                onClick = { vm.launch { model.accept(open.id) } },
                enabled = !busy && model.adult && model.method,
                modifier = Modifier.fillMaxWidth().testTag("agreement.accept"),
            ) { Text(copy.text(Copy.Key.AcceptSubmit)) }
            OutlinedButton(
                onClick = onDecline,
                enabled = !busy,
                colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.error),
                modifier = Modifier.fillMaxWidth().testTag("agreement.decline"),
            ) { Text(copy.text(Copy.Key.DeclineSubmit)) }
        } else {
            open.expiresAt?.let {
                val name = who(if (a.role == Role.creator) Role.invitee else Role.creator)
                Text(copy.text(Copy.Key.DetailWaiting, mapOf("name" to name, "date" to CalendarDate.day(it))))
            }
            if (open.author == a.role) {
                if (a.role == Role.creator && !a.inviteeJoined) {
                    TextButton(onClick = { vm.launch { model.renewLink() } }, enabled = !busy) { Text(copy.text(Copy.Key.InviteRenew)) }
                    Text(copy.text(Copy.Key.InviteRenewBody), style = MaterialTheme.typography.bodySmall)
                }
                TextButton(
                    onClick = { vm.launch { model.withdraw(open.id) } },
                    enabled = !busy,
                    colors = ButtonDefaults.textButtonColors(contentColor = MaterialTheme.colorScheme.error),
                ) { Text(copy.text(Copy.Key.WithdrawSubmit)) }
            }
        }
    }
}

@Composable
private fun Accepted(copy: Copy, v: Version, who: (Role) -> String) {
    if (v.acceptedBy.isEmpty()) return
    Text(
        copy.text(Copy.Key.DetailAccepted, mapOf("names" to v.acceptedBy.joinToString(", ") { who(it) })),
        style = MaterialTheme.typography.bodySmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
}

/** Shows a new share link once. The person shares it however they like; the app never sends it. */
@Composable
fun ShareLinkDialog(copy: Copy, link: String, name: String, expires: String?, onDone: () -> Unit) {
    val context = LocalContext.current
    var copied by remember { mutableStateOf(false) }
    AlertDialog(
        onDismissRequest = onDone,
        title = { Text(copy.text(Copy.Key.InviteTitle)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(copy.text(Copy.Key.InviteBody, mapOf("name" to name.ifEmpty { "—" }, "date" to (expires ?: "—"))))
                Button(onClick = { share(context, link) }, modifier = Modifier.fillMaxWidth().testTag("invite.share")) {
                    Text(copy.text(Copy.Key.InviteShare))
                }
                OutlinedButton(
                    onClick = {
                        copySecret(context, link)
                        copied = true
                    },
                    modifier = Modifier.fillMaxWidth(),
                ) { Text(copy.text(if (copied) Copy.Key.InviteCopied else Copy.Key.InviteCopy)) }
            }
        },
        confirmButton = {
            TextButton(onClick = onDone, modifier = Modifier.testTag("invite.done")) { Text(copy.text(Copy.Key.InviteDone)) }
        },
    )
}

private fun share(context: Context, link: String) {
    val send = Intent(Intent.ACTION_SEND).apply {
        type = "text/plain"
        putExtra(Intent.EXTRA_TEXT, link)
    }
    context.startActivity(Intent.createChooser(send, null))
}

/** Marked sensitive, so the system does not preview the link on screen. */
private fun copySecret(context: Context, link: String) {
    val clip = ClipData.newPlainText("", link)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
        clip.description.extras = PersistableBundle().apply { putBoolean(ClipDescription.EXTRA_IS_SENSITIVE, true) }
    }
    context.getSystemService(ClipboardManager::class.java)?.setPrimaryClip(clip)
}

// endregion
