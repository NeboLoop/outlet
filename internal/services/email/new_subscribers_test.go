package email

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/outlet-sh/outlet/internal/db"
)

// A sequence for new subscribers only starts for a contact only when their
// subscription to its list began after the second of new_since, the moment
// it was turned on with the setting (both kept to the second: one that began
// in that same second may have come before it). Everyone on the list before then never starts
// it, by its tag rule or by hand, however often they are tagged later; one
// who joined since starts it once, and its exit tags end it as before. The
// moment is stamped when the sequence is turned on (setting it on a
// sequence that is off stamps nothing), kept while it is turned off and on
// again, and cleared with the setting.
func TestNewSubscribersOnlyStartsOnlyThoseWhoJoinedSinceItWasTurnedOn(t *testing.T) {
	_, store := newTestService(t)
	seqs := NewSequenceServiceWithBaseURL(store, nil, "https://mail.example.com")
	store.OnTagAdded(seqs.TagAdded)
	ctx := context.Background()
	conn := store.GetDB()
	for _, q := range []string{
		`INSERT INTO email_lists (id, public_id, org_id, name, slug) VALUES (1, 'users', 'org-a', 'Users', 'users')`,
		`INSERT INTO contacts (id, org_id, name, email, email_verified) VALUES
			('old', 'org-a', 'Old', 'old@x.example', 1),
			('edge', 'org-a', 'Edge', 'edge@x.example', 1),
			('same', 'org-a', 'Same', 'same@x.example', 1),
			('new', 'org-a', 'New', 'new@x.example', 1)`,
		`INSERT INTO list_subscribers (id, list_id, contact_id, status, subscribed_at) VALUES ('s-old', 1, 'old', 'active', '2026-01-01 00:00:00')`,
		`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active, exit_tags) VALUES
			('remind', 'org-a', 1, 'remind', 'Remind', 'manual', 0, '["customer"]'),
			('reach', 'org-a', 1, 'reach', 'Reach', 'manual', 0, '[]')`,
		`UPDATE email_sequences SET sequence_type = 'outreach' WHERE id = 'reach'`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('r1', 'org-a', 'remind', 1, 'S', 'B')`,
		`INSERT INTO sequence_entry_rules (id, sequence_id, trigger_type, source_id) VALUES ('rule', 'remind', 'tag_added', 'pay-step')`,
	} {
		if _, err := conn.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	setActive := func(on bool) {
		t.Helper()
		seq, err := store.GetSequenceByID(ctx, "remind")
		if err != nil {
			t.Fatal(err)
		}
		active := int64(0)
		if on {
			active = 1
		}
		if err := store.UpdateSequence(ctx, db.UpdateSequenceParams{
			ID: seq.ID, Name: seq.Name, TriggerEvent: seq.TriggerEvent, IsActive: sql.NullInt64{Int64: active, Valid: true},
			SendHour: seq.SendHour, SendTimezone: seq.SendTimezone, SequenceType: seq.SequenceType,
			OnCompletionSequenceID: seq.OnCompletionSequenceID, ListID: seq.ListID,
		}); err != nil {
			t.Fatal(err)
		}
	}
	newSince := func() sql.NullString {
		t.Helper()
		seq, err := store.GetSequenceByID(ctx, "remind")
		if err != nil {
			t.Fatal(err)
		}
		return seq.NewSince
	}
	tag := func(contact, tag string) {
		t.Helper()
		if _, err := store.AddContactTag(ctx, db.AddContactTagParams{ContactID: sql.NullString{String: contact, Valid: true}, Tag: tag}); err != nil {
			t.Fatal(err)
		}
	}
	count := func(q, contact string) int {
		t.Helper()
		var n int
		if err := conn.QueryRow(q, contact).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	runs := func(contact string) int {
		return count(`SELECT COUNT(*) FROM contact_sequence_state WHERE contact_id = ? AND sequence_id = 'remind'`, contact)
	}

	// Set while the sequence is off: nothing stamped yet.
	if since, err := SetNewSubscribersOnly(ctx, store, "remind", true); err != nil || since != "" {
		t.Fatalf("new subscribers only on a sequence that is off: since %q, %v; want nothing stamped", since, err)
	}
	if got := newSince(); got.Valid {
		t.Fatalf("new_since %q before the sequence was turned on", got.String)
	}
	setActive(true)
	since := newSince()
	if !since.Valid {
		t.Fatal("turning the sequence on stamped no new_since")
	}
	at, err := time.Parse(time.DateTime, since.String)
	if err != nil {
		t.Fatalf("new_since %q: %v", since.String, err)
	}

	// Edge joined a second before it was turned on, same in the second it
	// was turned on; new joins a second after.
	if _, err := conn.Exec(`INSERT INTO list_subscribers (id, list_id, contact_id, status, subscribed_at) VALUES ('s-edge', 1, 'edge', 'active', ?), ('s-same', 1, 'same', 'active', ?)`,
		at.Add(-time.Second).Format(time.DateTime), at.Format(time.DateTime)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SubscribeToList(ctx, db.SubscribeToListParams{ID: "s-new", ListID: 1, ContactID: "new",
		SubscribedAt: sql.NullString{String: at.Add(time.Second).Format(time.DateTime), Valid: true}}); err != nil {
		t.Fatal(err)
	}

	for _, c := range []string{"old", "edge", "same", "new"} {
		tag(c, "pay-step")
	}
	for c, want := range map[string]int{"old": 0, "edge": 0, "same": 0, "new": 1} {
		if got := runs(c); got != want {
			t.Errorf("%s: %d runs of the sequence, want %d", c, got, want)
		}
	}

	// By hand, the same rule.
	if err := seqs.StartSequenceByID(ctx, "old", "remind"); err != nil {
		t.Fatal(err)
	}
	if runs("old") != 0 {
		t.Error("a start by ID enrolled a contact on the list before the sequence was turned on")
	}
	seq, err := store.GetSequenceByID(ctx, "remind")
	if err != nil {
		t.Fatal(err)
	}
	if reason, err := StartRefusal(ctx, store, "old", seq.SequenceType.String, seq.ListID, seq.ExitTags, seq.NewSince); err != nil || reason != JoinedBefore {
		t.Fatalf("refusal for a contact on the list before: %q, %v; want %q", reason, err, JoinedBefore)
	}

	// Once: tagged again, still one run and one email queued.
	if err := store.RemoveContactTag(ctx, db.RemoveContactTagParams{ContactID: sql.NullString{String: "new", Valid: true}, Tag: "pay-step"}); err != nil {
		t.Fatal(err)
	}
	tag("new", "pay-step")
	if got := runs("new"); got != 1 {
		t.Errorf("tagged again: %d runs, want 1", got)
	}
	if got := count(`SELECT COUNT(*) FROM email_queue WHERE contact_id = ? AND template_id = 'r1'`, "new"); got != 1 {
		t.Errorf("tagged again: %d emails queued, want 1", got)
	}

	// The exit tags end it as before.
	tag("new", "customer")
	var reason string
	if err := conn.QueryRow(`SELECT stopped_reason FROM contact_sequence_state WHERE contact_id = 'new' AND sequence_id = 'remind'`).Scan(&reason); err != nil {
		t.Fatal(err)
	}
	if reason != "tag: customer" {
		t.Errorf("exit tag: stopped reason %q, want %q", reason, "tag: customer")
	}

	// Turned off and on again: the moment it was first turned on stays.
	setActive(false)
	setActive(true)
	if got := newSince(); got != since {
		t.Errorf("new_since after off and on again: %q, want %q", got.String, since.String)
	}
	// The setting set again while on keeps it too.
	if got, err := SetNewSubscribersOnly(ctx, store, "remind", true); err != nil || got != since.String {
		t.Errorf("set again while on: %q, %v; want %q", got, err, since.String)
	}

	// Cleared: the sequence starts for everyone on its list again.
	if got, err := SetNewSubscribersOnly(ctx, store, "remind", false); err != nil || got != "" {
		t.Fatalf("cleared: since %q, %v", got, err)
	}
	if got := newSince(); got.Valid {
		t.Errorf("new_since %q after the setting was cleared", got.String)
	}
	seq, err = store.GetSequenceByID(ctx, "remind")
	if err != nil {
		t.Fatal(err)
	}
	if reason, err := StartRefusal(ctx, store, "old", seq.SequenceType.String, seq.ListID, seq.ExitTags, seq.NewSince); err != nil || reason != "" {
		t.Errorf("refusal once cleared: %q, %v; want none", reason, err)
	}

	// Set on a sequence that is on: stamped at once.
	if got, err := SetNewSubscribersOnly(ctx, store, "remind", true); err != nil || got == "" {
		t.Errorf("set on a sequence that is on: %q, %v; want stamped now", got, err)
	}

	// An outreach sequence mails prospects, who join no list: refused.
	if _, err := SetNewSubscribersOnly(ctx, store, "reach", true); !errors.Is(err, ErrNewSubscribersNeedList) {
		t.Errorf("new subscribers only on an outreach sequence: %v, want %v", err, ErrNewSubscribersNeedList)
	}
}
