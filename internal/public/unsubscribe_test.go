package public

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The unsubscribe pages are in the contact's language (its base language
// when the exact one isn't written), else English.
func TestUnsubscribePagesAreInTheContactsLanguage(t *testing.T) {
	h, store := newSubscribeFixture(t)
	for _, q := range []string{
		`INSERT INTO contacts (id, org_id, name, email, language) VALUES ('ana', 'org1', 'Ana', 'ana@example.com', 'pt-BR'), ('ken', 'org1', 'Ken', 'ken@example.com', 'ja')`,
		`INSERT INTO email_campaigns (id, org_id, name, subject, html_body) VALUES ('camp', 'org1', 'C', 'S', '<p>B</p>')`,
		`INSERT INTO campaign_sends (id, campaign_id, contact_id, tracking_token) VALUES ('cs1', 'camp', 'ana', 'tok-ana'), ('cs2', 'camp', 'ken', 'tok-ken')`,
	} {
		_, err := store.GetDB().Exec(q)
		require.NoError(t, err, q)
	}
	get := func(token string) string {
		rec := httptest.NewRecorder()
		h.HandleUnsubscribe(rec, httptest.NewRequest(http.MethodGet, "/u/"+token, nil))
		require.Equal(t, http.StatusOK, rec.Code)
		return html.UnescapeString(rec.Body.String())
	}

	page := get("tok-ana")
	assert.Contains(t, page, `<html lang="pt">`)
	assert.Contains(t, page, "Tem certeza de que deseja cancelar a inscrição de")
	assert.Contains(t, page, `<span class="email">ana@example.com</span>`)

	page = get("tok-ken")
	assert.Contains(t, page, `<html lang="en">`, "no Japanese page: English")
	assert.Contains(t, page, "Are you sure you want to unsubscribe")

	form := url.Values{"confirm": {"yes"}}
	req := httptest.NewRequest(http.MethodPost, "/u/tok-ana", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.HandleUnsubscribe(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, html.UnescapeString(rec.Body.String()), "Inscrição cancelada")
}
