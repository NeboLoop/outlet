package contacts

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/db/migrations"
	"github.com/outlet-sh/outlet/internal/middleware"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// PUT /sdk/v1/contacts/:id saves its custom fields on the lists the contact
// is on that define them, and the contact's language; reads return both.
func TestUpdateContact_SavesCustomFieldsAndLanguage(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db")+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range []string{
		`INSERT INTO organizations (id, name, slug, api_key) VALUES ('org-a', 'A', 'a', 'key-a')`,
		`INSERT INTO email_lists (id, public_id, org_id, name, slug) VALUES (1, 'p1', 'org-a', 'News', 'news'), (2, 'p2', 'org-a', 'Beta', 'beta')`,
		`INSERT INTO custom_fields (id, list_id, name, field_key) VALUES ('f1', 1, 'Plan', 'plan'), ('f2', 2, 'Plan', 'plan'), ('f3', 2, 'Seats', 'seats')`,
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'org-a', 'Ana', 'ana@example.com')`,
		`INSERT INTO list_subscribers (id, list_id, contact_id, status) VALUES ('s1', 1, 'ana', 'active'), ('s2', 2, 'ana', 'active')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}
	s := &svc.ServiceContext{DB: db.NewStore(conn)}
	ctx := context.WithValue(context.Background(), middleware.OrgIDKey, "org-a")

	out, err := NewUpdateContactLogic(ctx, s).UpdateContact(&types.UpdateContactRequest{
		Id: "ana@example.com", Language: "pt_br",
		CustomFields: map[string]string{"plan": "pro", "seats": "5", "undefined": "x"},
	})
	require.NoError(t, err)
	assert.Equal(t, "pt-BR", out.Language)
	assert.Equal(t, map[string]string{"plan": "pro", "seats": "5"}, out.CustomFields)

	var values []string
	rows, err := conn.Query(`SELECT cfv.subscriber_id || ':' || cf.field_key || '=' || cfv.value FROM custom_field_values cfv JOIN custom_fields cf ON cf.id = cfv.field_id ORDER BY 1`)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var v string
		require.NoError(t, rows.Scan(&v))
		values = append(values, v)
	}
	assert.Equal(t, []string{"s1:plan=pro", "s2:plan=pro", "s2:seats=5"}, values)

	got, err := NewGetContactLogic(ctx, s).GetContact(&types.GetContactRequest{Id: "ana"})
	require.NoError(t, err)
	assert.Equal(t, "pt-BR", got.Language)
	assert.Equal(t, "pro", got.CustomFields["plan"])

	_, err = NewUpdateContactLogic(ctx, s).UpdateContact(&types.UpdateContactRequest{Id: "ana", Language: "Portuguese"})
	assert.ErrorContains(t, err, "BCP 47")
}
