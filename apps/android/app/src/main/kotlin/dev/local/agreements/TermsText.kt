package dev.local.agreements

import dev.local.agreements.api.models.Agreement
import dev.local.agreements.api.models.AgreementState
import dev.local.agreements.api.models.AgreementSummary
import dev.local.agreements.api.models.FieldProblem
import dev.local.agreements.api.models.Role
import dev.local.agreements.api.models.Terms
import dev.local.agreements.api.models.Version
import dev.local.agreements.api.models.VersionState
import java.math.BigDecimal
import java.text.NumberFormat
import java.time.Instant
import java.time.LocalDate
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.util.Currency
import java.util.Locale

val emptyTerms = Terms(
    creatorName = "", inviteeName = "", what = "", doneWhen = "", due = "", dueDate = "", amountCents = 0, currency = "",
)

fun Terms.nameOf(role: Role) = if (role == Role.creator) creatorName else inviteeName

fun Terms.otherNameFor(role: Role) = if (role == Role.creator) inviteeName else creatorName

private val brazil: Locale = Locale.forLanguageTag("pt-BR")

object Money {
    private val amount = Regex("""(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d{1,2}))?""")
    private const val MAX_CENTS = 100_000_000_000L

    /**
     * Reads a Brazilian amount such as "1.500,50", "150" or "R$ 99,9" into centavos.
     * An empty value is no amount; anything unreadable is null, never a guess.
     */
    fun cents(raw: String): Long? {
        val text = raw.replace("R$", "").filterNot { it.isWhitespace() }
        if (text.isEmpty()) return 0
        val match = amount.matchEntire(text) ?: return null
        val whole = match.groupValues[1].replace(".", "")
        val fraction = match.groupValues[2].padEnd(2, '0')
        if (whole.length > 12) return null
        val cents = whole.toLong() * 100 + fraction.toLong()
        return cents.takeIf { it <= MAX_CENTS }
    }

    fun text(cents: Long): String =
        NumberFormat.getCurrencyInstance(brazil).apply { currency = Currency.getInstance("BRL") }
            .format(BigDecimal.valueOf(cents, 2))

    /** For the amount field: "1500,50", without a currency sign. */
    fun field(cents: Long): String = if (cents == 0L) "" else String.format(Locale.ROOT, "%d,%02d", cents / 100, cents % 100)
}

object CalendarDate {
    private val saoPaulo: ZoneId = ZoneId.of("America/Sao_Paulo")
    private val dayFormat = DateTimeFormatter.ofPattern("dd/MM/yyyy", brazil)
    private val momentFormat = DateTimeFormatter.ofPattern("dd/MM/yyyy, HH:mm", brazil)

    /** A calendar date, never shifted by a time zone. */
    fun text(ymd: String): String = parse(ymd)?.format(dayFormat) ?: ymd

    fun parse(ymd: String): LocalDate? = try {
        LocalDate.parse(ymd)
    } catch (_: Exception) {
        null
    }

    /** The date picker works in UTC milliseconds at midnight. */
    fun fromPicker(millis: Long): String = Instant.ofEpochMilli(millis).atZone(ZoneOffset.UTC).toLocalDate().toString()

    fun toPicker(ymd: String): Long? = parse(ymd)?.atStartOfDay(ZoneOffset.UTC)?.toInstant()?.toEpochMilli()

    fun moment(at: OffsetDateTime): String = at.atZoneSameInstant(saoPaulo).format(momentFormat)

    fun day(at: OffsetDateTime): String = at.atZoneSameInstant(saoPaulo).format(dayFormat)
}

enum class DisplayStatus(val id: String) {
    Draft("draft"), AwaitingYou("awaiting_you"), AwaitingOther("awaiting_other"), Active("active"),
    Changed("changed"), Declined("declined"), Withdrawn("withdrawn"), Expired("expired");

    val strong get() = this == AwaitingYou || this == Changed

    fun copyKey(): Copy.Key = copyKeyOf("status.$id") ?: Copy.Key.StatusDraft

    companion object {
        fun of(state: AgreementState, changePending: Boolean, needsResponse: Boolean) =
            when (state) {
                AgreementState.draft -> Draft
                AgreementState.awaiting_acceptance -> if (needsResponse) AwaitingYou else AwaitingOther
                AgreementState.active -> if (changePending) Changed else Active
                AgreementState.declined -> Declined
                AgreementState.withdrawn -> Withdrawn
                AgreementState.expired -> Expired
            }
    }
}

fun copyKeyOf(id: String): Copy.Key? = Copy.Key.entries.firstOrNull { it.id == id }

val Agreement.needsResponse get() = versions.any { it.state == VersionState.sent && role !in it.acceptedBy }
val Agreement.myDraft get() = versions.firstOrNull { it.state == VersionState.draft && it.author == role }
val Agreement.offer get() = versions.firstOrNull { it.state == VersionState.sent }
val Agreement.current get() = versions.firstOrNull { it.state == VersionState.active }
val Agreement.closed get() = state in setOf(AgreementState.declined, AgreementState.withdrawn, AgreementState.expired)
val Agreement.everSent get() = versions.any { it.number > 0 }
val Agreement.status get() = DisplayStatus.of(state, changePending, needsResponse)
val AgreementSummary.status get() = DisplayStatus.of(state, changePending, needsResponse)

/** The terms both people last saw together: the open offer, else the active or latest version. */
val Agreement.shown: Version? get() = offer ?: current ?: versions.filter { it.number > 0 }.maxByOrNull { it.number }

fun Agreement.title(copy: Copy): String {
    val line = (shown?.terms ?: myDraft?.terms)?.what?.lineSequence()?.firstOrNull().orEmpty()
    return if (line.isBlank()) copy.text(Copy.Key.ListUntitled) else line.take(80)
}

data class TermsChange(val label: Copy.Key, val before: String, val after: String)

/** Every changed field, before and after, so no change is hidden. */
fun changes(before: Terms, after: Terms, role: Role): List<TermsChange> {
    fun due(t: Terms) = when (t.due) {
        "date" -> CalendarDate.text(t.dueDate)
        "no_date" -> "—"
        else -> ""
    }
    fun amount(t: Terms) = if (t.amountCents == 0L) "—" else Money.text(t.amountCents)
    val creator = if (role == Role.creator) Copy.Key.TermsYourName else Copy.Key.TermsOtherName
    val invitee = if (role == Role.creator) Copy.Key.TermsOtherName else Copy.Key.TermsYourName
    return listOf(
        TermsChange(creator, before.creatorName, after.creatorName),
        TermsChange(invitee, before.inviteeName, after.inviteeName),
        TermsChange(Copy.Key.TermsWhat, before.what, after.what),
        TermsChange(Copy.Key.TermsDoneWhen, before.doneWhen, after.doneWhen),
        TermsChange(Copy.Key.TermsDue, due(before), due(after)),
        TermsChange(Copy.Key.TermsAmount, amount(before), amount(after)),
    ).filter { it.before != it.after }
}

fun fieldLabel(field: String, role: Role): Copy.Key =
    when (field) {
        "creator_name" -> if (role == Role.creator) Copy.Key.TermsYourName else Copy.Key.TermsOtherName
        "invitee_name" -> if (role == Role.creator) Copy.Key.TermsOtherName else Copy.Key.TermsYourName
        "what" -> Copy.Key.TermsWhat
        "done_when" -> Copy.Key.TermsDoneWhen
        "due", "due_date" -> Copy.Key.TermsDue
        else -> Copy.Key.TermsAmount
    }

fun FieldProblem.Problem.copyKey(): Copy.Key = copyKeyOf("terms.error.$value") ?: Copy.Key.TermsErrorInvalid

fun AgreementError.copyKey(): Copy.Key =
    when (kind) {
        AgreementError.Kind.Unauthenticated -> Copy.Key.ErrorUnauthenticated
        AgreementError.Kind.NotFound -> Copy.Key.ErrorNotFound
        AgreementError.Kind.Conflict -> Copy.Key.ErrorConflict
        AgreementError.Kind.Closed -> Copy.Key.ErrorClosed
        AgreementError.Kind.NoChange -> Copy.Key.ErrorNoChange
        AgreementError.Kind.InvitationRefused -> Copy.Key.ErrorInvitationRefused
        AgreementError.Kind.InvitationClosed -> Copy.Key.ErrorInvitationClosed
        AgreementError.Kind.InviteeEmailRequired -> Copy.Key.ErrorInviteeEmailRequired
        AgreementError.Kind.InvalidEmail -> Copy.Key.ErrorInvalidEmail
        AgreementError.Kind.AdultRequired -> Copy.Key.ErrorAdultRequired
        AgreementError.Kind.MethodRequired -> Copy.Key.ErrorMethodRequired
        AgreementError.Kind.TooManyRequests -> Copy.Key.ErrorTooManyRequests
        AgreementError.Kind.Unavailable -> Copy.Key.ErrorUnavailable
        AgreementError.Kind.InvalidTerms -> Copy.Key.ErrorInvalidTerms
        AgreementError.Kind.Connection -> Copy.Key.ErrorGeneric
        AgreementError.Kind.Storage -> Copy.Key.AuthErrorStorage
    }
