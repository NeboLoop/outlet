package email

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
)

// A contact gets their exact language, else its base language, else the
// original; no language, or one with no translation, gets the original.
func TestPickLanguage(t *testing.T) {
	have := []string{"es", "pt", "pt-BR"}
	for want, got := range map[string]string{
		"pt-BR": "pt-BR", // exact
		"pt-PT": "pt",    // base
		"es-MX": "es",    // base
		"fr":    "",      // missing: the master
		"":      "",      // unknown: the master
	} {
		if p := PickLanguage(want, have); p != got {
			t.Errorf("%q: got %q, want %q", want, p, got)
		}
	}
}

func newTranslatedStep(t *testing.T) (*SequenceService, *db.Store) {
	t.Helper()
	_, store := newTestService(t)
	for _, q := range []string{
		`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event) VALUES ('seq', 'org-a', 's', 'S', 'manual')`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body, template_type) VALUES ('t1', 'org-a', 'seq', 1, 'Welcome', '<p>Hello</p>', 'none')`,
	} {
		if _, err := store.GetDB().Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	return NewSequenceServiceWithBaseURL(store, nil, "https://mail.example.com"), store
}

func stepMaster(t *testing.T, store *db.Store) Content {
	t.Helper()
	step, err := store.GetTemplateByID(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	return StepContent(step)
}

// A queued step goes out in the contact's translation, picked when it is
// sent: exact, then base, then the original when none fits.
func TestRenderQueuedSendsTheContactsTranslation(t *testing.T) {
	seqs, store := newTranslatedStep(t)
	ctx := context.Background()
	for lang, subject := range map[string]string{"es": "Bienvenido", "pt": "Bem-vindo"} {
		if _, err := SetTranslation(ctx, store, StepTranslation, "t1", stepMaster(t, store), Translation{Language: lang, Subject: subject, HTMLBody: "<p>" + subject + "</p>"}); err != nil {
			t.Fatal(err)
		}
	}
	for lang, want := range map[string]string{"es": "Bienvenido", "pt-BR": "Bem-vindo", "fr": "Welcome", "": "Welcome"} {
		subject, html := seqs.renderQueued(ctx, db.GetPendingEmailsRow{
			TemplateID: sql.NullString{String: "t1", Valid: true}, Subject: "Welcome", HtmlBody: "<p>Hello</p>",
			TemplateType: sql.NullString{String: "none", Valid: true}, Email: "ana@x.example", OrgID: "org-a", Language: lang,
		})
		if subject != want || (want == "Welcome") != (html == "<p>Hello</p>") {
			t.Errorf("%q: got %q, %q; want %q", lang, subject, html, want)
		}
	}
}

// Once the original changes, its translations read as stale, and still send
// until they are replaced.
func TestTranslationGoesStaleWhenTheOriginalChanges(t *testing.T) {
	_, store := newTranslatedStep(t)
	ctx := context.Background()
	made, err := SetTranslation(ctx, store, StepTranslation, "t1", stepMaster(t, store), Translation{Language: "ES", Subject: "Bienvenido", HTMLBody: "<p>Hola</p>"})
	if err != nil || made.Stale || made.Language != "es" {
		t.Fatalf("made: %+v, %v", made, err)
	}
	if _, err := store.GetDB().Exec(`UPDATE email_templates SET html_body = '<p>Hello there</p>' WHERE id = 't1'`); err != nil {
		t.Fatal(err)
	}
	master := stepMaster(t, store)
	got, err := GetTranslation(ctx, store, StepTranslation, "t1", "es", master)
	if err != nil || !got.Stale || got.SourceVersion == master.Version() {
		t.Fatalf("after the edit: %+v, %v", got, err)
	}
	if c := Localize(ctx, store, StepTranslation, "t1", "ana@x.example", "es", master); c.Subject != "Bienvenido" {
		t.Errorf("a stale translation still sends: got %q", c.Subject)
	}
	again, err := SetTranslation(ctx, store, StepTranslation, "t1", master, Translation{Language: "es", Subject: "Bienvenido", HTMLBody: "<p>Hola, ¿qué tal?</p>"})
	if err != nil || again.Stale {
		t.Errorf("replaced: %+v, %v", again, err)
	}
	if _, err := SetTranslation(ctx, store, StepTranslation, "t1", master, Translation{Language: "fr", Subject: "Bienvenue"}); !errors.Is(err, ErrInvalidTranslation) {
		t.Errorf("a translation without the original's HTML: %v", err)
	}
}
