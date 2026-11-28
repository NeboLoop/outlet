package email

import (
	"context"
	"database/sql"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
)

// A language is stored as its canonical BCP 47 tag; anything else is refused
// with what to send instead.
func TestNormalizeLanguage(t *testing.T) {
	for in, want := range map[string]string{"": "", "es": "es", "PT_br": "pt-BR", " en-us ": "en-US", "zh-hant": "zh-Hant"} {
		if got, err := NormalizeLanguage(in); err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := NormalizeLanguage("Spanish"); err == nil {
		t.Error("Spanish is not a language tag")
	}
}

// The variables a contact was enrolled with fill merge tags in that
// sequence's emails, over their list custom field of the same name.
func TestRenderQueuedFillsEnrollmentVariables(t *testing.T) {
	_, store := newTestService(t)
	seqs := NewSequenceServiceWithBaseURL(store, nil, "https://mail.example.com")
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO email_lists (id, public_id, org_id, name, slug) VALUES (1, 'news', 'org-a', 'News', 'news')`,
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'org-a', 'Ana', 'ana@x.example')`,
		`INSERT INTO list_subscribers (id, list_id, contact_id, status) VALUES ('sub', 1, 'ana', 'active')`,
		`INSERT INTO custom_fields (id, list_id, name, field_key) VALUES ('f-plan', 1, 'Plan', 'plan'), ('f-city', 1, 'City', 'city')`,
		`INSERT INTO custom_field_values (id, subscriber_id, field_id, value) VALUES ('v1', 'sub', 'f-plan', 'free'), ('v2', 'sub', 'f-city', 'Lima')`,
		`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event) VALUES ('seq', 'org-a', 1, 's', 'S', 'manual')`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body, template_type) VALUES ('t1', 'org-a', 'seq', 1, 'On {{plan}}', '<p>{{plan}} in {{city}}</p>', 'none')`,
	} {
		if _, err := store.GetDB().Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	if _, err := store.CreateContactSequenceState(ctx, db.CreateContactSequenceStateParams{
		ID: "st", ContactID: sql.NullString{String: "ana", Valid: true}, SequenceID: sql.NullString{String: "seq", Valid: true},
		CurrentPosition: sql.NullInt64{Int64: 1, Valid: true}, Variables: `{"plan":"pro"}`,
	}); err != nil {
		t.Fatal(err)
	}
	subject, html := seqs.renderQueued(ctx, db.GetPendingEmailsRow{
		ContactID: sql.NullString{String: "ana", Valid: true}, TemplateID: sql.NullString{String: "t1", Valid: true},
		Subject: "On {{plan}}", HtmlBody: "<p>{{plan}} in {{city}}</p>", TemplateType: sql.NullString{String: "none", Valid: true},
		Email: "ana@x.example", Name: "Ana", OrgID: "org-a",
	})
	if subject != "On pro" || html != "<p>pro in Lima</p>" {
		t.Errorf("got %q, %q", subject, html)
	}
}
