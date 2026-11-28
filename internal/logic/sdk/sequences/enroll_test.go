package sequences

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/db/migrations"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func newEnrollTest(t *testing.T, fixtures ...string) (*svc.ServiceContext, *sql.DB) {
	t.Helper()
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db")+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range append([]string{
		`INSERT INTO organizations (id, name, slug, api_key, mailing_address) VALUES ('org-a', 'A', 'a', 'key-a', '1 Main St, Provo UT')`,
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'org-a', 'Ana', 'ana@example.com')`,
		`INSERT INTO email_sequences (id, org_id, slug, name, trigger_event, is_active) VALUES ('seq', 'org-a', 'welcome', 'Welcome', 'manual', 1)`,
		`INSERT INTO email_templates (id, org_id, sequence_id, position, subject, html_body) VALUES ('t1', 'org-a', 'seq', 1, 'Hi {{plan}}', '<p>Hi</p>')`,
	}, fixtures...) {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}
	store := db.NewStore(conn)
	return &svc.ServiceContext{DB: store, Sequences: email.NewSequenceServiceWithBaseURL(store, nil, "https://outlet.test")}, conn
}

// An enrollment keeps its variables for the sequence's merge tags, sets the
// contact's language, and queues the first email.
func TestEnroll_KeepsVariablesAndLanguage(t *testing.T) {
	s, conn := newEnrollTest(t)
	out, err := Enroll(context.Background(), s, "org-a", &types.EnrollSequenceRequest{
		SequenceSlug: "welcome", Email: "ana@example.com", Variables: map[string]string{"plan": "pro"}, Language: "es",
	})
	require.NoError(t, err)
	require.True(t, out.Success)

	var vars, lang string
	var queued int
	require.NoError(t, conn.QueryRow(`SELECT variables FROM contact_sequence_state WHERE id = ?`, out.EnrollmentId).Scan(&vars))
	require.NoError(t, conn.QueryRow(`SELECT language FROM contacts WHERE id = 'ana'`).Scan(&lang))
	require.NoError(t, conn.QueryRow(`SELECT COUNT(*) FROM email_queue WHERE template_id = 't1' AND status = 'pending'`).Scan(&queued))
	assert.JSONEq(t, `{"plan":"pro"}`, vars)
	assert.Equal(t, "es", lang)
	assert.Equal(t, 1, queued)
}
