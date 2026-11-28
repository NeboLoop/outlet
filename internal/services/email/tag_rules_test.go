package email

import (
	"context"
	"database/sql"
	"testing"
	"time"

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

// When a step's time comes its tag condition is checked: a contact it
// doesn't fit skips it (recorded on the queued email), and the next step is
// queued with its delay counted from the skip. One it fits gets it.
func TestStepTagConditionSkipsAndCountsTheDelayFromTheSkip(t *testing.T) {
	sender, store := newTestService(t)
	seqs := NewSequenceServiceWithBaseURL(store, sender, "https://mail.example.com")
	ctx := context.Background()
	conn := store.GetDB()
	for _, q := range []string{
		`UPDATE organizations SET mailing_address = '1 Main St, Provo UT' WHERE id = 'org-a'`,
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'org-a', 'Ana', 'ana@x.example'), ('vip', 'org-a', 'Vi', 'vi@x.example'), ('cus', 'org-a', 'Cu', 'cu@x.example')`,
		`INSERT INTO contact_tags (contact_id, tag) VALUES ('vip', 'vip'), ('cus', 'customer')`,
		// No fixed send hour: each delay counts in hours.
		`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event, send_hour) VALUES ('seq', 'org-a', 's', 'S', 'manual', NULL)`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, delay_hours, subject, html_body, send_if_tag, send_unless_tag) VALUES
			('s1', 'org-a', 'seq', 1, 0, 'For VIPs', 'B', 'vip', ''),
			('s2', 'org-a', 'seq', 2, 48, 'Not for customers', 'B', '', 'customer'),
			('s3', 'org-a', 'seq', 3, 24, 'Last', 'B', '', '')`,
	} {
		if _, err := conn.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	for _, c := range []string{"ana", "vip", "cus"} {
		if err := seqs.StartSequenceByID(ctx, c, "seq"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.Exec(`UPDATE email_queue SET scheduled_for = '2000-01-01T00:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	if _, err := seqs.ProcessPendingEmails(ctx, 10); err != nil {
		t.Fatal(err)
	}
	status := func(contact, step string) (status, reason string) {
		t.Helper()
		var r sql.NullString
		if err := conn.QueryRow(`SELECT status, error_message FROM email_queue WHERE contact_id = ? AND template_id = ?`, contact, step).Scan(&status, &r); err != nil {
			t.Fatal(contact, step, err)
		}
		return status, r.String
	}

	// ana lacks vip: step 1 skipped, step 2 queued 48 hours from the skip.
	if st, reason := status("ana", "s1"); st != "skipped" || reason != "skipped: the contact doesn't have the tag vip" {
		t.Errorf("ana s1: %s %q", st, reason)
	}
	var due string
	if err := conn.QueryRow(`SELECT scheduled_for FROM email_queue WHERE contact_id = 'ana' AND template_id = 's2'`).Scan(&due); err != nil {
		t.Fatal("ana's step 2 is queued:", err)
	}
	if at, err := time.Parse(time.RFC3339, due); err != nil || at.Sub(time.Now()) < 47*time.Hour || at.Sub(time.Now()) > 49*time.Hour {
		t.Errorf("ana s2 due %s, want 48 hours from the skip", due)
	}
	// vip has the tag: step 1 goes (it reaches delivery, unconfigured here).
	if st, _ := status("vip", "s1"); st == "skipped" {
		t.Error("vip gets step 1")
	}

	// cus reaches step 2, which skips a customer.
	if _, err := conn.Exec(`UPDATE email_queue SET scheduled_for = '2000-01-01T00:00:00Z' WHERE contact_id = 'cus' AND status = 'pending'`); err != nil {
		t.Fatal(err)
	}
	if _, err := seqs.ProcessPendingEmails(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if st, reason := status("cus", "s2"); st != "skipped" || reason != "skipped: the contact has the tag customer" {
		t.Errorf("cus s2: %s %q", st, reason)
	}
	if st, _ := status("cus", "s3"); st != "pending" {
		t.Errorf("cus s3 is queued after the skip: %s", st)
	}
}
