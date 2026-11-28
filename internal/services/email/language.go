package email

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/outlet-sh/outlet/internal/db"

	"golang.org/x/text/language"
)

// NormalizeLanguage is a contact's or a translation's language as Outlet
// stores it: a BCP 47 tag in its canonical case ("es", "pt-BR", "zh-Hant").
// "pt_br" and "PT-br" are read as "pt-BR". An empty value is "" (no language
// known: the master version is sent).
func NormalizeLanguage(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	tag, err := language.Parse(strings.ReplaceAll(s, "_", "-"))
	if err != nil {
		return "", fmt.Errorf("language %q is not a language tag: use a BCP 47 tag such as es, fr or pt-BR", s)
	}
	return tag.String(), nil
}

// PickLanguage is which version of an email a contact whose language is want
// gets, of the languages it is translated into: want itself (pt-BR), else
// its base language (pt), else "" (the master version).
func PickLanguage(want string, have []string) string {
	if want == "" {
		return ""
	}
	if slices.Contains(have, want) {
		return want
	}
	if base, _, ok := strings.Cut(want, "-"); ok && slices.Contains(have, base) {
		return base
	}
	return ""
}

// SetContactLanguage stores lang, a language NormalizeLanguage returned, as
// the contact's, and updates contact. An empty lang leaves the contact's
// language as it is: a caller that doesn't know it never clears it.
func SetContactLanguage(ctx context.Context, store *db.Store, contact *db.Contact, lang string) error {
	if lang == "" || lang == contact.Language {
		return nil
	}
	if err := store.SetContactLanguage(ctx, db.SetContactLanguageParams{ID: contact.ID, Language: lang}); err != nil {
		return fmt.Errorf("save the contact's language: %w", err)
	}
	contact.Language = lang
	return nil
}
