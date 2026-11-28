package email

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/outlet-sh/outlet/internal/db"

	"github.com/zeromicro/go-zero/core/logx"
)

// A sequence step and a transactional email each have one master version
// (the step or email itself) and any number of translations, one per
// language. A contact gets the translation for their language, else its base
// language, else the master (PickLanguage); a missing translation never
// stops a send. Each translation records the master version it was made
// from, so reads show it as out of date (stale) once the master changes; a
// stale translation still sends until it is replaced.

// Content is one version of an email's words.
type Content struct {
	Subject, HTML, Text string
}

// Version identifies the master's words: a hash of its subject, HTML and
// text. A translation records the version it was made from.
func (c Content) Version() string {
	h := sha256.Sum256([]byte(c.Subject + "\x00" + c.HTML + "\x00" + c.Text))
	return hex.EncodeToString(h[:8])
}

// Translated says what a translation belongs to.
type Translated int

const (
	StepTranslation          Translated = iota // a sequence step (email_templates)
	TransactionalTranslation                   // a transactional email (transactional_emails)
)

// Translation is one translation as reads show it.
type Translation struct {
	Language      string `json:"language"`
	Subject       string `json:"subject"`
	HTMLBody      string `json:"html_body"`
	PlainText     string `json:"plain_text"`
	SourceVersion string `json:"source_version"` // the master version it was made from
	Stale         bool   `json:"stale"`          // the master changed since: it still sends until replaced
	UpdatedAt     string `json:"updated_at"`
}

// ErrNoTranslation means the step or email has no translation in that
// language; ErrInvalidTranslation, that a translation can't be saved as given.
var (
	ErrNoTranslation      = errors.New("no translation in that language")
	ErrInvalidTranslation = errors.New("invalid translation")
)

// StepContent is a sequence step's master version.
func StepContent(t db.GetTemplateByIDRow) Content {
	return Content{Subject: t.Subject, HTML: t.HtmlBody, Text: t.PlainText.String}
}

// TransactionalContent is a transactional email's master version.
func TransactionalContent(t db.TransactionalEmail) Content {
	return Content{Subject: t.Subject, HTML: t.HtmlBody, Text: t.PlainText.String}
}

// translationLanguage is lang normalized, or ErrInvalidTranslation.
func translationLanguage(lang string) (string, error) {
	lang, err := NormalizeLanguage(lang)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidTranslation, err)
	}
	if lang == "" {
		return "", fmt.Errorf("%w: language is required: the BCP 47 tag of the translation, such as es or pt-BR", ErrInvalidTranslation)
	}
	return lang, nil
}

func translationOf(row db.EmailTemplateTranslation, master Content) Translation {
	return Translation{
		Language: row.Language, Subject: row.Subject, HTMLBody: row.HtmlBody, PlainText: row.PlainText,
		SourceVersion: row.SourceVersion, Stale: row.SourceVersion != master.Version(), UpdatedAt: row.UpdatedAt,
	}
}

func listTranslationRows(ctx context.Context, store *db.Store, of Translated, id string) ([]db.EmailTemplateTranslation, error) {
	if of == StepTranslation {
		return store.ListStepTranslations(ctx, id)
	}
	rows, err := store.ListTransactionalTranslations(ctx, id)
	out := make([]db.EmailTemplateTranslation, len(rows))
	for i, r := range rows {
		out[i] = db.EmailTemplateTranslation(r)
	}
	return out, err
}

// ListTranslations is every translation of the step or transactional email
// id, whose master is master, by language.
func ListTranslations(ctx context.Context, store *db.Store, of Translated, id string, master Content) ([]Translation, error) {
	rows, err := listTranslationRows(ctx, store, of, id)
	if err != nil {
		return nil, err
	}
	out := make([]Translation, 0, len(rows))
	for _, r := range rows {
		out = append(out, translationOf(r, master))
	}
	return out, nil
}

// GetTranslation is the translation of id in lang, or ErrNoTranslation.
func GetTranslation(ctx context.Context, store *db.Store, of Translated, id, lang string, master Content) (Translation, error) {
	lang, err := translationLanguage(lang)
	if err != nil {
		return Translation{}, err
	}
	all, err := ListTranslations(ctx, store, of, id, master)
	if err != nil {
		return Translation{}, err
	}
	for _, t := range all {
		if t.Language == lang {
			return t, nil
		}
	}
	return Translation{}, fmt.Errorf("%w: %s", ErrNoTranslation, lang)
}

// SetTranslation saves t as the translation of id in t.Language, replacing
// the one there, made from master as it is now. A translation carries every
// part its master sends: the subject when the master has one, the HTML when
// the master has HTML, else the plain text (an outreach step is text only).
func SetTranslation(ctx context.Context, store *db.Store, of Translated, id string, master Content, t Translation) (Translation, error) {
	lang, err := translationLanguage(t.Language)
	if err != nil {
		return Translation{}, err
	}
	var missing []string
	if master.Subject != "" && strings.TrimSpace(t.Subject) == "" {
		missing = append(missing, "subject")
	}
	if master.HTML != "" && strings.TrimSpace(t.HTMLBody) == "" {
		missing = append(missing, "html_body")
	}
	if master.HTML == "" && strings.TrimSpace(t.PlainText) == "" {
		missing = append(missing, "plain_text")
	}
	if len(missing) > 0 {
		return Translation{}, fmt.Errorf("%w: it needs %s, as the original has", ErrInvalidTranslation, strings.Join(missing, " and "))
	}
	var row db.EmailTemplateTranslation
	if of == StepTranslation {
		row, err = store.UpsertStepTranslation(ctx, db.UpsertStepTranslationParams{
			TemplateID: id, Language: lang, Subject: t.Subject, HtmlBody: t.HTMLBody, PlainText: t.PlainText, SourceVersion: master.Version(),
		})
	} else {
		var r db.TransactionalEmailTranslation
		r, err = store.UpsertTransactionalTranslation(ctx, db.UpsertTransactionalTranslationParams{
			TemplateID: id, Language: lang, Subject: t.Subject, HtmlBody: t.HTMLBody, PlainText: t.PlainText, SourceVersion: master.Version(),
		})
		row = db.EmailTemplateTranslation(r)
	}
	if err != nil {
		return Translation{}, fmt.Errorf("save the translation: %w", err)
	}
	return translationOf(row, master), nil
}

// DeleteTranslation removes the translation of id in lang, or returns
// ErrNoTranslation.
func DeleteTranslation(ctx context.Context, store *db.Store, of Translated, id, lang string) error {
	lang, err := translationLanguage(lang)
	if err != nil {
		return err
	}
	var n int64
	if of == StepTranslation {
		n, err = store.DeleteStepTranslation(ctx, db.DeleteStepTranslationParams{TemplateID: id, Language: lang})
	} else {
		n, err = store.DeleteTransactionalTranslation(ctx, db.DeleteTransactionalTranslationParams{TemplateID: id, Language: lang})
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: %s", ErrNoTranslation, lang)
	}
	return nil
}

// Localize is the version of the step or transactional email id that to,
// whose language is lang, gets: their translation (PickLanguage), else the
// master. It logs which language went, and never fails a send: when the
// translations can't be read the master goes.
func Localize(ctx context.Context, store *db.Store, of Translated, id, to, lang string, master Content) Content {
	if lang == "" {
		return master
	}
	rows, err := listTranslationRows(ctx, store, of, id)
	if err != nil {
		logx.Errorf("Translations of %s: %v; the original goes to %s", id, err, to)
		return master
	}
	have := make([]string, len(rows))
	for i, r := range rows {
		have[i] = r.Language
	}
	picked := PickLanguage(lang, have)
	for _, r := range rows {
		if r.Language == picked {
			logx.Infof("Email %s to %s, whose language is %s: in %s", id, to, lang, picked)
			return Content{Subject: r.Subject, HTML: r.HtmlBody, Text: r.PlainText}
		}
	}
	logx.Infof("Email %s to %s, whose language is %s: in the original (no %s translation)", id, to, lang, lang)
	return master
}
