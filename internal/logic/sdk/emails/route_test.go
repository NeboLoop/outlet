package emails_test

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/db/migrations"
	"github.com/outlet-sh/outlet/internal/errorx"
	"github.com/outlet-sh/outlet/internal/handler"
	"github.com/outlet-sh/outlet/internal/middleware"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/emersion/go-sasl"
	gosmtp "github.com/emersion/go-smtp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	_ "modernc.org/sqlite"
)

// inbox is an SMTP server that keeps the last message it was sent.
type inbox struct {
	mu    sync.Mutex
	rcpts []string
	data  []byte
}

func (b *inbox) NewSession(*gosmtp.Conn) (gosmtp.Session, error) { return &session{b: b}, nil }

type session struct {
	b     *inbox
	rcpts []string
}

func (s *session) AuthMechanisms() []string { return []string{sasl.Plain} }
func (s *session) Auth(string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(_, _, password string) error {
		if password != "smtp-secret" {
			return errors.New("bad password")
		}
		return nil
	}), nil
}
func (s *session) Mail(string, *gosmtp.MailOptions) error { return nil }
func (s *session) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	s.rcpts = append(s.rcpts, to)
	return nil
}
func (s *session) Data(r io.Reader) error {
	data, err := io.ReadAll(r)
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.b.rcpts, s.b.data = s.rcpts, data
	return err
}
func (s *session) Reset()        { s.rcpts = nil }
func (s *session) Logout() error { return nil }

// newAPI is the real server (its generated routes, middlewares and limits)
// for a brand that sends through a local SMTP server.
func newAPI(t *testing.T) (*httptest.Server, *inbox, *sql.DB) {
	t.Helper()
	box := &inbox{}
	smtpServer := gosmtp.NewServer(box)
	smtpServer.AllowInsecureAuth = true
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go smtpServer.Serve(ln)
	t.Cleanup(func() { smtpServer.Close() })
	_, port, _ := net.SplitHostPort(ln.Addr().String())

	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range []string{
		`INSERT INTO organizations (id, name, slug, api_key, from_email) VALUES ('org1', 'Brand', 'brand', 'k1', 'hello@a.example')`,
		`INSERT INTO domain_identities (id, org_id, domain, pathway_id) VALUES ('d1', 'org1', 'a.example', (SELECT id FROM sending_pathways WHERE org_id = 'org1'))`,
		`INSERT INTO suppression_list (org_id, email, email_lower) VALUES ('org1', 'gone@x.example', 'gone@x.example')`,
		`INSERT INTO platform_settings (key, value_text, category) VALUES ('smtp_host', '127.0.0.1', 'email'), ('smtp_port', '` + port + `', 'email'), ('smtp_user', 'outlet', 'email'), ('smtp_password', 'smtp-secret', 'email')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}

	errorx.SetupErrorHandler()
	var c rest.RestConf
	require.NoError(t, conf.LoadFromYamlBytes([]byte("Name: test\nHost: 127.0.0.1\nPort: 1\nLog: {Level: severe}\n"), &c))
	server := rest.MustNewServer(c)
	store := db.NewStore(conn)
	pass := func(next http.HandlerFunc) http.HandlerFunc { return next }
	handler.RegisterHandlers(server, &svc.ServiceContext{
		DB: store, EmailService: email.NewService(store, nil),
		APIKeyAuth: middleware.NewAPIKeyAuthMiddleware(store).Handle,
		LargeSend:  middleware.NewLargeSendMiddleware().Handle,
		Auth:       pass, AuthRateLimit: pass, NetworkAuth: pass,
	})
	s, err := rest.NewServerless(server)
	require.NoError(t, err)
	api := httptest.NewServer(http.HandlerFunc(s.Serve))
	t.Cleanup(api.Close)
	return api, box, conn
}

func post(t *testing.T, api *httptest.Server, path string, body []byte) (int, types.SendEmailResponse) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, api.URL+path, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "k1")
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	var out types.SendEmailResponse
	if res.StatusCode == http.StatusOK {
		require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	}
	return res.StatusCode, out
}

func TestSendEmailRoute_ShowsTheGroupAndDeliversToOne(t *testing.T) {
	api, box, conn := newAPI(t)

	code, out := post(t, api, "/sdk/v1/emails/", []byte(`{"to":"hidden@secret.example","subject":"s","body":"<p>x</p>",
		"display_to":["José <jose@x.example>","gone@x.example"],"display_cc":["cy@z.example"]}`))
	require.Equal(t, http.StatusOK, code)
	require.True(t, out.Success, out.Message) // a suppressed address may be shown: nothing goes to it
	assert.Equal(t, []string{"hidden@secret.example"}, box.rcpts)
	assert.NotContains(t, string(box.data), "secret.example")
	msg, err := mail.ReadMessage(bytes.NewReader(box.data))
	require.NoError(t, err)
	to, err := msg.Header.AddressList("To")
	require.NoError(t, err)
	require.Len(t, to, 2)
	assert.Equal(t, mail.Address{Name: "José", Address: "jose@x.example"}, *to[0])
	assert.Equal(t, "<cy@z.example>", msg.Header.Get("Cc"))

	var recorded string
	require.NoError(t, conn.QueryRow(`SELECT group_concat(to_email) FROM transactional_sends`).Scan(&recorded))
	assert.Equal(t, "hidden@secret.example", recorded)

	// An empty display_to says the group has only Cc recipients; a null one
	// is a missing one.
	for value, want := range map[string]string{"[]": "", "null": "<b@x.example>"} {
		_, out = post(t, api, "/sdk/v1/emails/", []byte(`{"to":"b@x.example","subject":"s","body":"x","display_to":`+value+`,"display_cc":["cy@z.example"]}`))
		require.True(t, out.Success, out.Message)
		assert.Equal(t, []string{"b@x.example"}, box.rcpts)
		msg, err := mail.ReadMessage(bytes.NewReader(box.data))
		require.NoError(t, err)
		assert.Equal(t, want, msg.Header.Get("To"), value)
		assert.Equal(t, "<cy@z.example>", msg.Header.Get("Cc"))
	}

	// Suppression keeps using "to".
	_, out = post(t, api, "/sdk/v1/emails/", []byte(`{"to":"gone@x.example","subject":"s","body":"x","display_to":["ok@x.example"]}`))
	assert.Equal(t, "suppressed", out.Status)

	_, out = post(t, api, "/sdk/v1/emails/", []byte(`{"to":"a@x.example","subject":"s","body":"x","display_cc":["a@x.example\r\nBcc: v@y.example"]}`))
	assert.False(t, out.Success)
	assert.Contains(t, out.Message, "display_cc contains a line break")
}

func TestSendEmailRoute_BodyLimit(t *testing.T) {
	const limit = 8 << 20
	api, box, _ := newAPI(t)
	// body is a request of exactly size bytes, nearly all one attachment.
	body := func(size int) ([]byte, []byte) {
		head, tail := `{"to":"a@x.example","subject":"s","body":"x","attachments":[{"filename":"a.bin","content":"`, `"}]}`
		n := (size - len(head) - len(tail)) / 4 * 4
		file := bytes.Repeat([]byte{0xfa, 0x17, 0x03}, n/4)
		b := []byte(head + base64.StdEncoding.EncodeToString(file) + tail)
		return append(b, strings.Repeat(" ", size-len(b))...), file
	}

	atLimit, file := body(limit)
	code, out := post(t, api, "/sdk/v1/emails/", atLimit)
	require.Equal(t, http.StatusOK, code)
	require.True(t, out.Success, out.Message)
	// The file arrives whole, and the message built from the largest request
	// is still one SES takes (10 MB).
	encoded := base64.StdEncoding.EncodeToString(file)
	assert.True(t, strings.Contains(strings.ReplaceAll(string(box.data), "\r\n", ""), encoded), "the attachment is not whole")
	assert.Less(t, len(box.data), 10_000_000)

	over, _ := body(limit + 1)
	code, _ = post(t, api, "/sdk/v1/emails/", over)
	assert.Equal(t, http.StatusRequestEntityTooLarge, code)

	// Other routes keep the server's 1 MB.
	big, _ := body(2 << 20)
	code, _ = post(t, api, "/sdk/v1/contacts", big)
	assert.Equal(t, http.StatusRequestEntityTooLarge, code)
}
