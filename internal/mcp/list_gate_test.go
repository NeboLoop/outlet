package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Over MCP, the way an AI client works: a tag starts a list's tag-rule
// sequence for the list's subscriber and for no one else, and enrolling a
// contact who is not on the list says why it did not.
func TestMCP_ListSequenceStartsOnlyForSubscribers(t *testing.T) {
	f := alpha(t)
	list := f.list("alpha")
	f.exec(`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'alpha-id', 'Ana', 'ana@example.com'), ('bo', 'alpha-id', 'Bo', 'bo@example.com')`)
	f.exec(`INSERT INTO list_subscribers (id, list_id, contact_id, status) VALUES ('sub', ?, 'ana', 'active')`, list)
	f.exec(`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, is_active) VALUES ('seq', 'alpha-id', ?, 'vip', 'VIP', 'manual', 1)`, list)
	f.exec(`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('t1', 'alpha-id', 'seq', 1, 'Hi', '<p>Hi</p>')`)
	f.exec(`INSERT INTO sequence_entry_rules (id, sequence_id, trigger_type, source_id) VALUES ('r', 'seq', 'tag_added', 'vip')`)
	enrolled := func(contact string) int {
		var n int
		require.NoError(t, f.store.GetDB().QueryRow(`SELECT COUNT(*) FROM contact_sequence_state WHERE contact_id = ? AND sequence_id = 'seq'`, contact).Scan(&n))
		return n
	}

	f.ok("contact", map[string]any{"action": "add_tags", "id": "bo", "tags": "vip"}, nil)
	assert.Zero(t, enrolled("bo"), "a tag started the list's sequence for a contact not on the list")
	f.ok("contact", map[string]any{"action": "add_tags", "id": "ana", "tags": "vip"}, nil)
	assert.Equal(t, 1, enrolled("ana"), "a tag on the list's subscriber starts its sequence")

	var out struct {
		Success bool
		Message string
	}
	f.ok("email", map[string]any{"resource": "enrollment", "action": "enroll", "sequence_id": "seq", "contact_id": "bo"}, &out)
	assert.False(t, out.Success)
	assert.Contains(t, out.Message, "not subscribed to the sequence's list")
	assert.Zero(t, enrolled("bo"))
}
