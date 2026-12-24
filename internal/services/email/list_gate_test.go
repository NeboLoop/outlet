package email

import (
	"context"
	"database/sql"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
)

// A sequence that is not an outreach sequence starts only for a contact
// actively subscribed to its list. A tag rule starts it for the subscriber
// and for no one else: not someone never on the list, not someone who
// unsubscribed, not someone still waiting to confirm. A start by ID is held
// to the same rule.
func TestTagRuleStartsOnlyTheListsSubscribers(t *testing.T) {
	sender, store := newTestService(t)
	seqs := NewSequenceServiceWithBaseURL(store, sender, "https://mail.example.com")
	store.OnTagAdded(seqs.TagAdded)
	ctx := context.Background()
	conn := store.GetDB()

	for _, q := range []string{
		`INSERT INTO email_lists (id, public_id, org_id, name, slug) VALUES (1, 'news', 'org-a', 'News', 'news')`,
		`INSERT INTO contacts (id, org_id, name, email, email_verified) VALUES
			('ana', 'org-a', 'Ana', 'ana@x.example', 1),
			('bo', 'org-a', 'Bo', 'bo@x.example', 1),
			('cy', 'org-a', 'Cy', 'cy@x.example', 1),
			('di', 'org-a', 'Di', 'di@x.example', 1)`,
		`INSERT INTO list_subscribers (id, list_id, contact_id, status) VALUES
			('s-ana', 1, 'ana', 'active'),
			('s-cy', 1, 'cy', 'unsubscribed'),
			('s-di', 1, 'di', 'pending')`,
		`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event) VALUES ('on-tag', 'org-a', 1, 't', 'T', 'manual')`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('t1', 'org-a', 'on-tag', 1, 'S', 'B')`,
		`INSERT INTO sequence_entry_rules (id, sequence_id, trigger_type, source_id) VALUES ('r', 'on-tag', 'tag_added', 'vip')`,
	} {
		if _, err := conn.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	started := func(contact string) bool {
		var n int
		if err := conn.QueryRow(`SELECT COUNT(*) FROM contact_sequence_state WHERE contact_id = ? AND sequence_id = 'on-tag'`, contact).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n > 0
	}

	for _, c := range []string{"ana", "bo", "cy", "di"} {
		if _, err := store.AddContactTag(ctx, db.AddContactTagParams{ContactID: sql.NullString{String: c, Valid: true}, Tag: "vip"}); err != nil {
			t.Fatal(err)
		}
	}
	for c, want := range map[string]bool{"ana": true, "bo": false, "cy": false, "di": false} {
		if got := started(c); got != want {
			t.Errorf("%s started: %v, want %v", c, got, want)
		}
	}

	if err := seqs.StartSequenceByID(ctx, "bo", "on-tag"); err != nil {
		t.Fatal(err)
	}
	if started("bo") {
		t.Error("a start by ID enrolled a contact not on the list")
	}

	reason, err := StartRefusal(ctx, store, "bo", "lifecycle", sql.NullInt64{Int64: 1, Valid: true}, "", sql.NullString{})
	if err != nil || reason != NotSubscribed {
		t.Fatalf("refusal for a non-subscriber: %q, %v", reason, err)
	}
	if reason, err := StartRefusal(ctx, store, "bo", "outreach", sql.NullInt64{Int64: 1, Valid: true}, "", sql.NullString{}); err != nil || reason != "" {
		t.Fatalf("an outreach sequence is not held to list subscription: %q, %v", reason, err)
	}
}
