package mcp

import (
	"encoding/json"
	"testing"

	"github.com/outlet-sh/outlet/internal/services/email"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These drive the contact language, custom field, enrollment, translation
// and tag-rule actions over MCP, the way an AI client calls them.

// alpha returns a fixture with mike signed in to brand alpha in session s1.
func alpha(t *testing.T) *mcpFixture {
	t.Helper()
	f := newMCPFixture(t)
	// Wired as svc.NewServiceContext wires them.
	f.handler.svc.Sequences = email.NewSequenceServiceWithBaseURL(f.store, nil, "https://outlet.test")
	f.store.OnTagAdded(f.handler.svc.Sequences.TagAdded)
	f.exec(`UPDATE organizations SET mailing_address = '1 Main St, Provo UT' WHERE id = 'alpha-id'`)
	f.initialize("mike", "s1")
	_, isErr := f.call("mike", "s1", "brand", map[string]any{"resource": "brand", "action": "select", "slug": "alpha"})
	require.False(t, isErr)
	return f
}

func (f *mcpFixture) exec(q string, args ...any) {
	f.t.Helper()
	_, err := f.store.GetDB().Exec(q, args...)
	require.NoError(f.t, err, q)
}

// ok calls a tool, requires success, and decodes its JSON result into out.
func (f *mcpFixture) ok(tool string, args map[string]any, out any) string {
	f.t.Helper()
	text, isErr := f.call("mike", "s1", tool, args)
	require.False(f.t, isErr, text)
	if out != nil {
		require.NoError(f.t, json.Unmarshal([]byte(text), out), text)
	}
	return text
}

func TestMCP_ContactCreateSetsLanguage(t *testing.T) {
	f := alpha(t)
	var c struct{ ID, Language string }
	f.ok("contact", map[string]any{"action": "create", "email": "ana@example.com", "language": "PT_br"}, &c)
	assert.Equal(t, "pt-BR", c.Language)

	text, isErr := f.call("mike", "s1", "contact", map[string]any{"action": "create", "email": "bo@example.com", "language": "Portuguese"})
	assert.True(t, isErr)
	assert.Contains(t, text, "BCP 47")
}

func TestMCP_ContactUpdateSetsLanguageAndCustomFields(t *testing.T) {
	f := alpha(t)
	list := f.list("alpha")
	f.exec(`INSERT INTO custom_fields (id, list_id, name, field_key) VALUES ('f-plan', ?, 'Plan', 'plan')`, list)
	f.exec(`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'alpha-id', 'Ana', 'ana@example.com')`)
	f.exec(`INSERT INTO list_subscribers (id, list_id, contact_id, status) VALUES ('sub', ?, 'ana', 'active')`, list)

	var up struct {
		Language             string
		CustomFieldsSaved    []string `json:"custom_fields_saved"`
		CustomFieldsNotSaved []string `json:"custom_fields_not_saved"`
	}
	f.ok("contact", map[string]any{"action": "update", "id": "ana", "language": "es", "custom_fields": map[string]any{"plan": "pro", "seats": "5"}}, &up)
	assert.Equal(t, "es", up.Language)
	assert.Equal(t, []string{"plan"}, up.CustomFieldsSaved)
	assert.Equal(t, []string{"seats"}, up.CustomFieldsNotSaved)
}

func TestMCP_ContactGetReadsLanguage(t *testing.T) {
	f := alpha(t)
	f.exec(`INSERT INTO contacts (id, org_id, name, email, language) VALUES ('ana', 'alpha-id', 'Ana', 'ana@example.com', 'fr')`)
	var got struct{ Language string }
	f.ok("contact", map[string]any{"action": "get", "id": "ana"}, &got)
	assert.Equal(t, "fr", got.Language)
	text := f.ok("contact", map[string]any{"action": "list"}, nil)
	assert.Contains(t, text, `"language":"fr"`)
}

func TestMCP_ListSubscribeSetsLanguage(t *testing.T) {
	f := alpha(t)
	list := f.list("alpha")
	var sub struct {
		ContactID string `json:"contact_id"`
	}
	f.ok("email", map[string]any{"resource": "list", "action": "subscribe", "id": list, "email": "ana@example.com", "language": "de"}, &sub)
	var lang string
	require.NoError(t, f.store.GetDB().QueryRow(`SELECT language FROM contacts WHERE id = ?`, sub.ContactID).Scan(&lang))
	assert.Equal(t, "de", lang)
}

// enrollment.enroll is the one enrollment: it queues the first email and
// keeps the variables and the language.
func TestMCP_EnrollmentEnrollKeepsVariables(t *testing.T) {
	f := alpha(t)
	f.exec(`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'alpha-id', 'Ana', 'ana@example.com')`)
	f.exec(`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event, is_active) VALUES ('seq', 'alpha-id', 'welcome', 'Welcome', 'manual', 1)`)
	f.exec(`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('t1', 'alpha-id', 'seq', 1, 'Hi', '<p>{{plan}}</p>')`)

	f.ok("email", map[string]any{"resource": "enrollment", "action": "enroll", "sequence_id": "seq", "contact_id": "ana", "variables": map[string]any{"plan": "pro"}, "language": "it"}, nil)
	var vars, lang string
	var queued int
	db := f.store.GetDB()
	require.NoError(t, db.QueryRow(`SELECT variables FROM contact_sequence_state WHERE contact_id = 'ana' AND sequence_id = 'seq'`).Scan(&vars))
	require.NoError(t, db.QueryRow(`SELECT language FROM contacts WHERE id = 'ana'`).Scan(&lang))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM email_queue WHERE template_id = 't1' AND status = 'pending'`).Scan(&queued))
	assert.JSONEq(t, `{"plan":"pro"}`, vars)
	assert.Equal(t, "it", lang)
	assert.Equal(t, 1, queued)
}

// step adds a sequence of alpha with one step, t1.
func (f *mcpFixture) step() {
	f.exec(`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event, is_active) VALUES ('seq', 'alpha-id', 'welcome', 'Welcome', 'manual', 1)`)
	f.exec(`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('t1', 'alpha-id', 'seq', 1, 'Welcome', '<p>Hello</p>')`)
}

type translationOut struct {
	ID            string
	MasterVersion string `json:"master_version"`
	Language      string
	Subject       string
	Stale         bool
	Translations  []struct {
		Language string
		Stale    bool
	}
}

func TestMCP_TranslationSet(t *testing.T) {
	f := alpha(t)
	f.step()
	var out translationOut
	f.ok("email", map[string]any{"resource": "translation", "action": "set", "template_id": "t1", "language": "pt_br", "subject": "Bem-vindo", "html_body": "<p>Olá</p>"}, &out)
	assert.Equal(t, "pt-BR", out.Language)
	assert.False(t, out.Stale)
	assert.NotEmpty(t, out.MasterVersion)

	text, isErr := f.call("mike", "s1", "email", map[string]any{"resource": "translation", "action": "set", "template_id": "t1", "language": "es", "subject": "Hola"})
	assert.True(t, isErr)
	assert.Contains(t, text, "html_body")
}

func TestMCP_TranslationList(t *testing.T) {
	f := alpha(t)
	f.step()
	f.ok("email", map[string]any{"resource": "translation", "action": "set", "template_id": "t1", "language": "es", "subject": "Bienvenido", "html_body": "<p>Hola</p>"}, nil)
	// The original changes after the translation was made.
	f.ok("email", map[string]any{"resource": "template", "action": "update", "id": "t1", "subject": "Welcome aboard"}, nil)

	var out translationOut
	f.ok("email", map[string]any{"resource": "translation", "action": "list", "template_id": "t1"}, &out)
	require.Len(t, out.Translations, 1)
	assert.Equal(t, "es", out.Translations[0].Language)
	assert.True(t, out.Translations[0].Stale)

	var got translationOut
	f.ok("email", map[string]any{"resource": "template", "action": "get", "id": "t1"}, &got)
	require.Len(t, got.Translations, 1)
	assert.True(t, got.Translations[0].Stale, "template.get shows the stale flag")
}

func TestMCP_TranslationGet(t *testing.T) {
	f := alpha(t)
	f.step()
	f.ok("email", map[string]any{"resource": "translation", "action": "set", "template_id": "t1", "language": "es", "subject": "Bienvenido", "html_body": "<p>Hola</p>"}, nil)
	var out translationOut
	f.ok("email", map[string]any{"resource": "translation", "action": "get", "template_id": "t1", "language": "es"}, &out)
	assert.Equal(t, "Bienvenido", out.Subject)
	text, isErr := f.call("mike", "s1", "email", map[string]any{"resource": "translation", "action": "get", "template_id": "t1", "language": "de"})
	assert.True(t, isErr)
	assert.Contains(t, text, "no translation")
}

func TestMCP_TranslationDelete(t *testing.T) {
	f := alpha(t)
	f.step()
	f.ok("email", map[string]any{"resource": "translation", "action": "set", "template_id": "t1", "language": "es", "subject": "Bienvenido", "html_body": "<p>Hola</p>"}, nil)
	f.ok("email", map[string]any{"resource": "translation", "action": "delete", "template_id": "t1", "language": "es"}, nil)
	var out translationOut
	f.ok("email", map[string]any{"resource": "translation", "action": "list", "template_id": "t1"}, &out)
	assert.Empty(t, out.Translations)
}

// receipt adds a transactional email of alpha, rcpt.
func (f *mcpFixture) receipt() {
	f.exec(`INSERT INTO transactional_emails (id, org_id, name, slug, subject, html_body) VALUES ('rcpt', 'alpha-id', 'Receipt', 'receipt', 'Your receipt', '<p>Thanks</p>')`)
}

func TestMCP_TransactionalSetTranslation(t *testing.T) {
	f := alpha(t)
	f.receipt()
	var out translationOut
	f.ok("transactional", map[string]any{"action": "set_translation", "id": "rcpt", "language": "es", "subject": "Tu recibo", "html_body": "<p>Gracias</p>"}, &out)
	assert.Equal(t, "es", out.Language)
	assert.False(t, out.Stale)
}

func TestMCP_TransactionalListTranslations(t *testing.T) {
	f := alpha(t)
	f.receipt()
	f.ok("transactional", map[string]any{"action": "set_translation", "id": "rcpt", "language": "es", "subject": "Tu recibo", "html_body": "<p>Gracias</p>"}, nil)
	f.ok("transactional", map[string]any{"action": "update", "id": "rcpt", "html_body": "<p>Thank you</p>"}, nil)
	var out translationOut
	f.ok("transactional", map[string]any{"action": "list_translations", "id": "rcpt"}, &out)
	require.Len(t, out.Translations, 1)
	assert.True(t, out.Translations[0].Stale)
	var got translationOut
	f.ok("transactional", map[string]any{"action": "get", "id": "rcpt"}, &got)
	require.Len(t, got.Translations, 1)
	assert.True(t, got.Translations[0].Stale)
}

func TestMCP_TransactionalGetTranslation(t *testing.T) {
	f := alpha(t)
	f.receipt()
	f.ok("transactional", map[string]any{"action": "set_translation", "id": "rcpt", "language": "es", "subject": "Tu recibo", "html_body": "<p>Gracias</p>"}, nil)
	var out translationOut
	f.ok("transactional", map[string]any{"action": "get_translation", "id": "rcpt", "language": "es"}, &out)
	assert.Equal(t, "Tu recibo", out.Subject)
}

func TestMCP_TransactionalDeleteTranslation(t *testing.T) {
	f := alpha(t)
	f.receipt()
	f.ok("transactional", map[string]any{"action": "set_translation", "id": "rcpt", "language": "es", "subject": "Tu recibo", "html_body": "<p>Gracias</p>"}, nil)
	f.ok("transactional", map[string]any{"action": "delete_translation", "id": "rcpt", "language": "es"}, nil)
	_, isErr := f.call("mike", "s1", "transactional", map[string]any{"action": "get_translation", "id": "rcpt", "language": "es"})
	assert.True(t, isErr)
}

// sequence.update sets exit tags; a tag added over MCP then ends the run, and
// enrollment.list says why.
func TestMCP_SequenceExitTags(t *testing.T) {
	f := alpha(t)
	f.step()
	f.exec(`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'alpha-id', 'Ana', 'ana@example.com')`)
	var up struct {
		ExitTags []string `json:"exit_tags"`
	}
	f.ok("email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "exit_tags": []string{" customer ", "customer", "churned"}}, &up)
	assert.Equal(t, []string{"customer", "churned"}, up.ExitTags)
	var got struct {
		ExitTags []string `json:"exit_tags"`
	}
	f.ok("email", map[string]any{"resource": "sequence", "action": "get", "id": "seq"}, &got)
	assert.Equal(t, []string{"customer", "churned"}, got.ExitTags)

	f.ok("email", map[string]any{"resource": "enrollment", "action": "enroll", "sequence_id": "seq", "contact_id": "ana"}, nil)
	f.ok("contact", map[string]any{"action": "add_tags", "id": "ana", "tags": "customer"}, nil)
	var list struct {
		Enrollments []struct {
			Status        string
			StoppedReason string `json:"stopped_reason"`
		}
	}
	f.ok("email", map[string]any{"resource": "enrollment", "action": "list", "contact_id": "ana"}, &list)
	require.Len(t, list.Enrollments, 1)
	assert.Equal(t, "stopped", list.Enrollments[0].Status)
	assert.Equal(t, "tag: customer", list.Enrollments[0].StoppedReason)
	var pending int
	require.NoError(t, f.store.GetDB().QueryRow(`SELECT COUNT(*) FROM email_queue WHERE status = 'pending'`).Scan(&pending))
	assert.Zero(t, pending)

	f.ok("email", map[string]any{"resource": "sequence", "action": "update", "id": "seq", "exit_tags": []string{}}, &up)
	assert.Empty(t, up.ExitTags, "[] clears")
}

// template.update and template.create set a step's tag condition, reads show
// it, "" clears it, and an outreach step can't have one.
func TestMCP_TemplateTagCondition(t *testing.T) {
	f := alpha(t)
	f.step()
	var up struct {
		SendIfTag     string `json:"send_if_tag"`
		SendUnlessTag string `json:"send_unless_tag"`
	}
	f.ok("email", map[string]any{"resource": "template", "action": "update", "id": "t1", "send_unless_tag": "customer"}, &up)
	assert.Equal(t, "customer", up.SendUnlessTag)
	var got struct {
		Subject       string
		SendUnlessTag string `json:"send_unless_tag"`
	}
	f.ok("email", map[string]any{"resource": "template", "action": "get", "id": "t1"}, &got)
	assert.Equal(t, "customer", got.SendUnlessTag)
	assert.Equal(t, "Welcome", got.Subject, "the rest of the step is unchanged")

	f.ok("email", map[string]any{"resource": "template", "action": "update", "id": "t1", "send_unless_tag": ""}, &up)
	assert.Empty(t, up.SendUnlessTag, "empty clears")

	var made struct {
		ID        string
		SendIfTag string `json:"send_if_tag"`
	}
	f.ok("email", map[string]any{"resource": "template", "action": "create", "sequence_id": "seq", "subject": "VIP", "html_body": "<p>VIP</p>", "send_if_tag": "vip"}, &made)
	assert.Equal(t, "vip", made.SendIfTag)

	f.exec(`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event, sequence_type) VALUES ('cold', 'alpha-id', 'cold', 'Cold', 'manual', 'outreach')`)
	text, isErr := f.call("mike", "s1", "email", map[string]any{"resource": "template", "action": "create", "sequence_id": "cold", "subject": "Hi", "html_body": "<p>Hi</p>", "send_if_tag": "vip"})
	assert.True(t, isErr)
	assert.Contains(t, text, "outreach")
	var n int
	require.NoError(t, f.store.GetDB().QueryRow(`SELECT COUNT(*) FROM email_templates WHERE sequence_id = 'cold'`).Scan(&n))
	assert.Zero(t, n, "nothing is created when the condition is refused")
}
