package email

import (
	"context"
	"database/sql"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
)

// Adding a sequence's exit tag to a contact stops their run of it, with the
// tag as the reason, and cancels what it had waiting; other sequences go on,
// and a contact with the tag is not started on it again.
func TestExitTagStopsTheSequenceAndCancelsWaitingEmails(t *testing.T) {
	_, store := newTestService(t)
	seqs := NewSequenceServiceWithBaseURL(store, nil, "https://mail.example.com")
	store.OnTagAdded(seqs.TagAdded)
	ctx := context.Background()
	conn := store.GetDB()
	for _, q := range []string{
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'org-a', 'Ana', 'ana@x.example'), ('bo', 'org-a', 'Bo', 'bo@x.example')`,
		`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event, exit_tags) VALUES
			('nurture', 'org-a', 'n', 'N', 'manual', '["customer"]'), ('news', 'org-a', 'w', 'W', 'manual', '[]')`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES
			('n1', 'org-a', 'nurture', 1, 'S', 'B'), ('w1', 'org-a', 'news', 1, 'S', 'B')`,
	} {
		if _, err := conn.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	for _, seq := range []string{"nurture", "news"} {
		if err := seqs.StartSequenceByID(ctx, "ana", seq); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := store.AddContactTag(ctx, db.AddContactTagParams{ContactID: sql.NullString{String: "ana", Valid: true}, Tag: "customer"}); err != nil {
		t.Fatal(err)
	}
	var reason, nurture, news string
	var active int
	if err := conn.QueryRow(`SELECT stopped_reason, is_active FROM contact_sequence_state WHERE contact_id = 'ana' AND sequence_id = 'nurture'`).Scan(&reason, &active); err != nil {
		t.Fatal(err)
	}
	if reason != "tag: customer" || active != 0 {
		t.Errorf("nurture: reason %q, active %d", reason, active)
	}
	if err := conn.QueryRow(`SELECT status FROM email_queue WHERE template_id = 'n1'`).Scan(&nurture); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(`SELECT status FROM email_queue WHERE template_id = 'w1'`).Scan(&news); err != nil {
		t.Fatal(err)
	}
	if nurture != "cancelled" || news != "pending" {
		t.Errorf("waiting emails: nurture %s, news %s", nurture, news)
	}

	if _, err := store.AddContactTag(ctx, db.AddContactTagParams{ContactID: sql.NullString{String: "bo", Valid: true}, Tag: "customer"}); err != nil {
		t.Fatal(err)
	}
	if err := seqs.StartSequenceByID(ctx, "bo", "nurture"); err != nil {
		t.Fatal(err)
	}
	var started int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM contact_sequence_state WHERE contact_id = 'bo'`).Scan(&started); err != nil {
		t.Fatal(err)
	}
	if started != 0 {
		t.Error("a contact with the exit tag is not started")
	}
}
