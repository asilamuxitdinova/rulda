// Package signup holds the rules for a pilot sign-up contact.
package signup

import (
	"errors"
	"regexp"
	"strings"
)

type Kind string

const (
	KindPhone    Kind = "phone"
	KindTelegram Kind = "telegram"
)

var ErrInvalidContact = errors.New("enter a phone number or a @telegram username")

var (
	// Telegram usernames: 5–32 characters, letters, digits and underscores,
	// starting with a letter. We require the leading @ so a bare number is
	// never mistaken for a username.
	telegramRe = regexp.MustCompile(`^@[A-Za-z][A-Za-z0-9_]{4,31}$`)
	// Characters people type inside phone numbers.
	phoneJunk = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	digitsRe  = regexp.MustCompile(`^\+?\d+$`)
)

// Normalize checks a contact and returns it in one canonical form, so the
// same person typed two ways is stored once:
//
//	"@Aziz_19"          -> "@aziz_19"       (telegram)
//	"90 123 45 67"      -> "+998901234567"  (phone, Uzbek local number)
//	"998 90 123-45-67"  -> "+998901234567"
//	"+7 912 345 67 89"  -> "+79123456789"
func Normalize(raw string) (string, Kind, error) {
	s := strings.TrimSpace(raw)

	if strings.HasPrefix(s, "@") {
		if !telegramRe.MatchString(s) {
			return "", "", ErrInvalidContact
		}
		// Telegram usernames are case-insensitive.
		return strings.ToLower(s), KindTelegram, nil
	}

	p := phoneJunk.Replace(s)
	if !digitsRe.MatchString(p) {
		return "", "", ErrInvalidContact
	}
	hasPlus := strings.HasPrefix(p, "+")
	d := strings.TrimPrefix(p, "+")

	switch {
	case !hasPlus && len(d) == 9:
		// Uzbek number without the country code, e.g. 90 123 45 67.
		return "+998" + d, KindPhone, nil
	case len(d) >= 10 && len(d) <= 15:
		// E.164 allows at most 15 digits.
		return "+" + d, KindPhone, nil
	default:
		return "", "", ErrInvalidContact
	}
}
