package emails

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

// A template_slug send goes in the send's language, else the recipient
// contact's, through the template's translation for it, else the original.
func TestSend_TemplateGoesInTheRecipientsLanguage(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db")+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range []string{
		`INSERT INTO organizations (id, name, slug, api_key) VALUES ('org1', 'Brand', 'brand', 'k1')`,
		`INSERT INTO contacts (id, org_id, name, email, language) VALUES ('ana', 'org1', 'Ana', 'ana@example.com', 'es-MX'), ('bo', 'org1', 'Bo', 'bo@example.com', 'fr')`,
		`INSERT INTO transactional_emails (id, org_id, name, slug, subject, html_body) VALUES ('rcpt', 'org1', 'Receipt', 'receipt', 'Your receipt', '<p>Thanks</p>')`,
		`INSERT INTO transactional_email_translations (template_id, language, subject, html_body, source_version) VALUES
			('rcpt', 'es', 'Tu recibo', '<p>Gracias</p>', 'v'), ('rcpt', 'pt', 'Seu recibo', '<p>Obrigado</p>', 'v')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}
	store := db.NewStore(conn)
	org, err := store.GetOrganizationByID(context.Background(), "org1")
	require.NoError(t, err)
	s := &svc.ServiceContext{DB: store, EmailService: email.NewService(store, nil)}
	subjectSent := func(to, lang string) string {
		t.Helper()
		// No delivery is configured: the send is recorded, then fails.
		resp, _ := Send(context.Background(), s, org, &types.SendEmailRequest{To: to, TemplateSlug: "receipt", Language: lang}, ViaAPI)
		var subject string
		require.NoError(t, conn.QueryRow(`SELECT subject FROM transactional_sends WHERE tracking_token = ?`, resp.MessageId).Scan(&subject))
		return subject
	}

	assert.Equal(t, "Tu recibo", subjectSent("ana@example.com", ""), "the contact's language, by its base")
	assert.Equal(t, "Seu recibo", subjectSent("ana@example.com", "pt-BR"), "the send's language wins")
	assert.Equal(t, "Your receipt", subjectSent("bo@example.com", ""), "no French translation: the original")
	assert.Equal(t, "Your receipt", subjectSent("nobody@example.com", ""), "no contact: the original")
}
