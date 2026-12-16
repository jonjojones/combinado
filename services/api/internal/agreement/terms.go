package agreement

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Limits are in characters (runes), not bytes.
const (
	MaxNameLength = 80
	MaxWhatLength = 2000
	MaxDoneLength = 500
	// MaxAmountCents is R$ 1 billion, well inside what a JSON number holds exactly.
	MaxAmountCents int64 = 100_000_000_000
	CurrencyBRL          = "BRL"
)

// Due says whether a date was chosen. "No date for now" is a choice, never a default.
type Due string

const (
	DueUnset  Due = ""
	DueOnDate Due = "date"
	DueNoDate Due = "no_date"
)

// Terms is what both people accept: who, what, when and how they know it is done.
//
// It holds only values, so a copy can never change the original. It deliberately has
// no category, user type, rate, interest, penalty, index or accrual field.
type Terms struct {
	CreatorName string
	InviteeName string
	What        string
	DoneWhen    string
	Due         Due
	// DueDate is a calendar date (YYYY-MM-DD), without a time zone.
	DueDate string
	// AmountCents is a fixed amount in centavos; zero means no amount.
	AmountCents int64
	Currency    string
}

type Problem string

const (
	ProblemRequired   Problem = "required"
	ProblemTooLong    Problem = "too_long"
	ProblemCharacters Problem = "invalid_characters"
	ProblemInvalid    Problem = "invalid"
)

type FieldProblem struct {
	Field   string
	Problem Problem
}

// InvalidTermsError names fields and codes, never what was typed, so it is safe to log.
type InvalidTermsError struct{ Problems []FieldProblem }

func (e *InvalidTermsError) Error() string {
	parts := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		parts[i] = p.Field + ":" + string(p.Problem)
	}
	return "invalid terms: " + strings.Join(parts, ",")
}

func (t Terms) normalized() Terms {
	t.CreatorName = strings.TrimSpace(t.CreatorName)
	t.InviteeName = strings.TrimSpace(t.InviteeName)
	t.What = strings.TrimSpace(strings.ReplaceAll(t.What, "\r\n", "\n"))
	t.DoneWhen = strings.TrimSpace(strings.ReplaceAll(t.DoneWhen, "\r\n", "\n"))
	return t
}

// check allows gaps while drafting; complete terms are required only to send.
func (t Terms) check(complete bool) error {
	var found []FieldProblem
	add := func(field string, p Problem) { found = append(found, FieldProblem{field, p}) }

	text := func(field, value string, limit int, multiline bool) {
		switch {
		case !safeText(value, multiline):
			add(field, ProblemCharacters)
		case utf8.RuneCountInString(value) > limit:
			add(field, ProblemTooLong)
		case complete && !hasVisible(value):
			add(field, ProblemRequired)
		}
	}
	text("creator_name", t.CreatorName, MaxNameLength, false)
	text("invitee_name", t.InviteeName, MaxNameLength, false)
	text("what", t.What, MaxWhatLength, true)
	text("done_when", t.DoneWhen, MaxDoneLength, true)

	switch t.Due {
	case DueUnset:
		if complete {
			add("due", ProblemRequired)
		}
		if t.DueDate != "" {
			add("due_date", ProblemInvalid)
		}
	case DueNoDate:
		if t.DueDate != "" {
			add("due_date", ProblemInvalid)
		}
	case DueOnDate:
		if t.DueDate == "" {
			if complete {
				add("due_date", ProblemRequired)
			}
		} else if d, err := time.Parse(time.DateOnly, t.DueDate); err != nil || d.Year() < 1900 {
			add("due_date", ProblemInvalid)
		}
	default:
		add("due", ProblemInvalid)
	}

	if t.AmountCents < 0 || t.AmountCents > MaxAmountCents {
		add("amount_cents", ProblemInvalid)
	}
	if (t.AmountCents == 0 && t.Currency != "") || (t.AmountCents != 0 && t.Currency != CurrencyBRL) {
		add("currency", ProblemInvalid)
	}

	if len(found) > 0 {
		return &InvalidTermsError{found}
	}
	return nil
}

// safeText rejects control and bidirectional-override characters: the latter can make
// the terms a person reads differ from the terms that are stored.
func safeText(s string, multiline bool) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			if !multiline {
				return false
			}
		case unicode.IsControl(r), unicode.Is(unicode.Bidi_Control, r), r == '\u2028', r == '\u2029':
			return false
		}
	}
	return true
}

func hasVisible(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSymbol(r) || unicode.IsPunct(r)
	})
}
