package sdk

import (
	"database/sql"
	"testing"
	"time"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A subscribe can say when the person signed up with the caller
// (subscribed_at, RFC 3339): a new subscription starts then, kept in UTC as
// the database keeps times, never later than now; an existing one keeps its
// own start unless the time given is earlier, which it moves back to; a
// time that is not RFC 3339 subscribes no one and says what to send. The
// double opt-in list takes it too.
func TestSubscribeToList_SubscribedAt(t *testing.T) {
	conn, s, ctx := newSubscribeHarness(t)
	subscribedAt := func(email string, list int) string {
		t.Helper()
		var at string
		require.NoError(t, conn.QueryRow(`SELECT ls.subscribed_at FROM list_subscribers ls JOIN contacts c ON c.id = ls.contact_id WHERE c.email = ? AND ls.list_id = ?`, email, list).Scan(&at))
		return at
	}
	subscribe := func(slug, email, at string) *types.Response {
		t.Helper()
		resp, err := NewSubscribeToListLogic(ctx, s).SubscribeToList(&types.SubscribeRequest{Slug: slug, Email: email, SubscribedAt: at})
		require.NoError(t, err)
		return resp
	}

	resp := subscribe("news", "ana@example.com", "2026-03-01T09:30:00-05:00")
	require.True(t, resp.Success, resp.Message)
	assert.Equal(t, "2026-03-01 14:30:00", subscribedAt("ana@example.com", 1))

	resp = subscribe("news", "ana@example.com", "2026-06-01T00:00:00Z")
	require.True(t, resp.Success, resp.Message)
	assert.Equal(t, "2026-03-01 14:30:00", subscribedAt("ana@example.com", 1), "an existing subscription keeps its own start")
	resp = subscribe("news", "ana@example.com", "")
	require.True(t, resp.Success, resp.Message)
	assert.Equal(t, "2026-03-01 14:30:00", subscribedAt("ana@example.com", 1), "a subscribe with no time keeps the start")
	resp = subscribe("news", "ana@example.com", "2025-11-20T08:00:00Z")
	require.True(t, resp.Success, resp.Message)
	assert.Equal(t, "2025-11-20 08:00:00", subscribedAt("ana@example.com", 1), "an earlier time moves the start back")

	before := time.Now().UTC().Add(-time.Second)
	resp = subscribe("news", "bo@example.com", time.Now().Add(48*time.Hour).Format(time.RFC3339))
	require.True(t, resp.Success, resp.Message)
	at, err := time.Parse(time.DateTime, subscribedAt("bo@example.com", 1))
	require.NoError(t, err)
	assert.False(t, at.Before(before) || at.After(time.Now().UTC().Add(time.Second)), "a time ahead of now starts now, got %s", at)

	resp = subscribe("news", "cy@example.com", "March 1st")
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Message, "RFC 3339")
	assert.Equal(t, 0, count(t, conn, `SELECT COUNT(*) FROM contacts WHERE email = 'cy@example.com'`))

	resp = subscribe("confirmed", "di@example.com", "2026-02-01T00:00:00Z")
	require.True(t, resp.Success, resp.Message)
	assert.Equal(t, "2026-02-01 00:00:00", subscribedAt("di@example.com", 2))
	resp = subscribe("confirmed", "di@example.com", "2026-01-15T00:00:00Z")
	require.True(t, resp.Success, resp.Message)
	assert.Equal(t, "2026-01-15 00:00:00", subscribedAt("di@example.com", 2), "an earlier time moves a double opt-in start back")
}

// A sequence for new subscribers only, turned on, never starts for a person
// who signed up with the caller before it was turned on, even when their
// subscription is made after (subscribed_at), by its tag rule or by hand,
// and even when another way in (an admin add, an import, the public page)
// put them on the list after it was turned on: the caller's subscribe with
// when they signed up moves that start back. A person who signs up after
// starts it.
func TestSubscribedAt_NewSubscribersOnly(t *testing.T) {
	conn, s, ctx := newSubscribeHarness(t)
	s.DB.OnTagAdded(s.Sequences.TagAdded)
	for _, q := range []string{
		`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active) VALUES ('remind', 'org-a', 1, 'remind', 'Remind', 'manual', 0)`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('r1', 'org-a', 'remind', 1, 'S', 'B')`,
		`INSERT INTO sequence_entry_rules (id, sequence_id, trigger_type, source_id) VALUES ('rule', 'remind', 'tag_added', 'pay-step')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}
	_, err := email.SetNewSubscribersOnly(ctx, s.DB, "remind", true)
	require.NoError(t, err)
	seq, err := s.DB.GetSequenceByID(ctx, "remind")
	require.NoError(t, err)
	require.NoError(t, s.DB.UpdateSequence(ctx, db.UpdateSequenceParams{
		ID: seq.ID, Name: seq.Name, TriggerEvent: seq.TriggerEvent, IsActive: sql.NullInt64{Int64: 1, Valid: true},
		SendHour: seq.SendHour, SendTimezone: seq.SendTimezone, SequenceType: seq.SequenceType,
		OnCompletionSequenceID: seq.OnCompletionSequenceID, ListID: seq.ListID,
	}))

	// Turned on a minute ago.
	_, err = conn.Exec(`UPDATE email_sequences SET new_since = datetime('now', '-1 minute') WHERE id = 'remind'`)
	require.NoError(t, err)

	// Put on the list just now by another way in, as an admin add or the
	// public page does: a subscription that starts now.
	_, err = conn.Exec(`INSERT INTO contacts (id, org_id, name, email, email_verified) VALUES ('walkin', 'org-a', 'Walk In', 'walkin@example.com', 1)`)
	require.NoError(t, err)
	_, err = s.DB.SubscribeToList(ctx, db.SubscribeToListParams{ID: "s-walkin", ListID: 1, ContactID: "walkin"})
	require.NoError(t, err)

	signedUp := time.Now().Add(-90 * 24 * time.Hour).Format(time.RFC3339)
	for email, at := range map[string]string{"old@example.com": signedUp, "walkin@example.com": signedUp, "fresh@example.com": ""} {
		resp, err := NewSubscribeToListLogic(ctx, s).SubscribeToList(&types.SubscribeRequest{Slug: "news", Email: email, SubscribedAt: at})
		require.NoError(t, err)
		require.True(t, resp.Success, resp.Message)
		c, err := s.DB.GetContactByOrgAndEmail(ctx, db.GetContactByOrgAndEmailParams{OrgID: sql.NullString{String: "org-a", Valid: true}, Email: email})
		require.NoError(t, err)
		_, err = s.DB.AddContactTag(ctx, db.AddContactTagParams{ContactID: sql.NullString{String: c.ID, Valid: true}, Tag: "pay-step"})
		require.NoError(t, err)
		require.NoError(t, s.Sequences.StartSequenceByID(ctx, c.ID, "remind"))
	}
	runs := func(email string) int {
		return count(t, conn, `SELECT COUNT(*) FROM contact_sequence_state css JOIN contacts c ON c.id = css.contact_id WHERE css.sequence_id = 'remind' AND c.email = '`+email+`'`)
	}
	assert.Equal(t, 0, runs("old@example.com"), "signed up before it was turned on")
	assert.Equal(t, 0, runs("walkin@example.com"), "signed up before it was turned on, put on the list since by another way in")
	assert.Equal(t, 1, runs("fresh@example.com"), "signed up after it was turned on")
}
