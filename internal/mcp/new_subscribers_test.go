package mcp

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Over MCP: a sequence that is off is set to new subscribers only and turned
// on in one update; the update and sequence.get show new_since, the moment
// it was turned on. Then a tag starts it for a contact who joined the list
// since and never for one on the list before. Set on an outreach sequence,
// it is refused and nothing changes.
func TestMCP_NewSubscribersOnly(t *testing.T) {
	f := alpha(t)
	list := f.list("alpha")
	f.exec(`INSERT INTO contacts (id, org_id, name, email) VALUES ('old', 'alpha-id', 'Old', 'old@example.com'), ('new', 'alpha-id', 'New', 'new@example.com')`)
	f.exec(`INSERT INTO list_subscribers (id, list_id, contact_id, status, subscribed_at) VALUES ('s-old', ?, 'old', 'active', '2026-01-01 00:00:00')`, list)
	f.exec(`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active) VALUES ('seq', 'alpha-id', ?, 'remind', 'Remind', 'manual', 0)`, list)
	f.exec(`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active, sequence_type) VALUES ('reach', 'alpha-id', ?, 'reach', 'Reach', 'manual', 0, 'outreach')`, list)
	f.exec(`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('t1', 'alpha-id', 'seq', 1, 'Hi', '<p>Hi</p>')`)
	f.exec(`INSERT INTO sequence_entry_rules (id, sequence_id, trigger_type, source_id) VALUES ('r', 'seq', 'tag_added', 'pay-step')`)

	var updated, got struct {
		Active   bool   `json:"active"`
		NewOnly  bool   `json:"new_subscribers_only"`
		NewSince string `json:"new_since"`
	}
	f.ok("email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "active": true, "new_subscribers_only": true}, &updated)
	require.True(t, updated.Active && updated.NewOnly, "%+v", updated)
	require.NotEmpty(t, updated.NewSince, "turned on with the setting: new_since stamped")
	f.ok("email", map[string]any{"resource": "sequence", "action": "get", "id": "seq"}, &got)
	assert.Equal(t, updated, got)

	since, err := time.Parse(time.DateTime, got.NewSince)
	require.NoError(t, err)
	f.exec(`INSERT INTO list_subscribers (id, list_id, contact_id, status, subscribed_at) VALUES ('s-new', ?, 'new', 'active', ?)`, list, since.Add(time.Second).Format(time.DateTime))
	enrolled := func(contact string) int {
		var n int
		require.NoError(t, f.store.GetDB().QueryRow(`SELECT COUNT(*) FROM contact_sequence_state WHERE contact_id = ? AND sequence_id = 'seq'`, contact).Scan(&n))
		return n
	}
	f.ok("contact", map[string]any{"action": "add_tags", "id": "old", "tags": "pay-step"}, nil)
	f.ok("contact", map[string]any{"action": "add_tags", "id": "new", "tags": "pay-step"}, nil)
	assert.Zero(t, enrolled("old"), "on the list before it was turned on")
	assert.Equal(t, 1, enrolled("new"), "joined the list since")

	text, isErr := f.call("mike", "s1", "email", map[string]any{"resource": "sequence", "action": "update", "id": "reach", "active": true, "new_subscribers_only": true})
	require.True(t, isErr, text)
	assert.Contains(t, text, "new subscribers only")
	var active, flag int
	require.NoError(t, f.store.GetDB().QueryRow(`SELECT is_active, new_subscribers_only FROM email_sequences WHERE id = 'reach'`).Scan(&active, &flag))
	assert.Zero(t, active+flag, "a refused update changes nothing")
}

// Turning a sequence on for new subscribers only is one save: the setting,
// the turn-on and the exit tags are kept together or not at all. When a part
// of the save fails, the sequence is not left on without its moment
// (new_since), when every contact on its list would start it.
func TestMCP_NewSubscribersOnlyTurnOnIsOneSave(t *testing.T) {
	f := alpha(t)
	list := f.list("alpha")
	f.exec(`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active) VALUES ('seq', 'alpha-id', ?, 'remind', 'Remind', 'manual', 0)`, list)
	// The exit tags cannot be saved.
	f.exec(`CREATE TRIGGER exit_tags_down BEFORE UPDATE OF exit_tags ON email_sequences BEGIN SELECT RAISE(ABORT, 'exit tags down'); END`)

	text, isErr := f.call("mike", "s1", "email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "active": true, "new_subscribers_only": true, "exit_tags": []string{"customer"}})
	require.True(t, isErr, text)
	var active, flag int
	var since sql.NullString
	require.NoError(t, f.store.GetDB().QueryRow(`SELECT is_active, new_subscribers_only, new_since FROM email_sequences WHERE id = 'seq'`).Scan(&active, &flag, &since))
	assert.Zero(t, active, "a save that failed turned the sequence on")
	assert.Zero(t, flag, "a save that failed kept new subscribers only")
	assert.False(t, since.Valid, "a save that failed stamped new_since %q", since.String)

	// Saved whole, it is on with its moment.
	f.exec(`DROP TRIGGER exit_tags_down`)
	var updated struct {
		Active   bool     `json:"active"`
		NewOnly  bool     `json:"new_subscribers_only"`
		NewSince string   `json:"new_since"`
		ExitTags []string `json:"exit_tags"`
	}
	f.ok("email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "active": true, "new_subscribers_only": true, "exit_tags": []string{"customer"}}, &updated)
	assert.True(t, updated.Active && updated.NewOnly, "%+v", updated)
	assert.NotEmpty(t, updated.NewSince)
	assert.Equal(t, []string{"customer"}, updated.ExitTags)
}

// new_subscribers_only sent as a string ("true", "false"), as a client
// whose tool list predates the field sends every value it does not know,
// is taken as the boolean it says; anything else is refused and changes
// nothing.
func TestMCP_NewSubscribersOnlyAsAString(t *testing.T) {
	f := alpha(t)
	list := f.list("alpha")
	f.exec(`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active) VALUES ('seq', 'alpha-id', ?, 'remind', 'Remind', 'manual', 0)`, list)

	var updated struct {
		Active   bool   `json:"active"`
		NewOnly  bool   `json:"new_subscribers_only"`
		NewSince string `json:"new_since"`
	}
	f.ok("email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "new_subscribers_only": "true"}, &updated)
	assert.True(t, updated.NewOnly, "%+v", updated)
	assert.False(t, updated.Active)
	assert.Empty(t, updated.NewSince, "set while off: nothing stamped")

	text, isErr := f.call("mike", "s1", "email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "new_subscribers_only": "maybe"})
	require.True(t, isErr, text)
	var flag int
	require.NoError(t, f.store.GetDB().QueryRow(`SELECT new_subscribers_only FROM email_sequences WHERE id = 'seq'`).Scan(&flag))
	assert.Equal(t, 1, flag, "a refused update changes nothing")

	f.ok("email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "new_subscribers_only": "false"}, &updated)
	assert.False(t, updated.NewOnly, "%+v", updated)
}
