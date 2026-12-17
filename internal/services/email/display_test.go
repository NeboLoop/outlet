package email

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rawHeader is the header block as sent, with what differs in each build
// (Date and the generated Message-ID) blanked.
func rawHeader(raw []byte) string {
	head, _, _ := strings.Cut(string(raw), "\r\n\r\n")
	return regexp.MustCompile(`(?m)^(Date|Message-ID): .*\r$`).ReplaceAllString(head, "$1: -\r")
}

func shown(t *testing.T, raw []byte, header string) []string {
	t.Helper()
	msg := parse(t, raw)
	if len(msg.Header[header]) == 0 {
		return nil
	}
	require.Len(t, msg.Header[header], 1)
	list, err := msg.Header.AddressList(header)
	require.NoError(t, err)
	var out []string
	for _, a := range list {
		out = append(out, strings.TrimSpace(a.Name+" "+a.Address))
	}
	return out
}

// Without display fields the headers are exactly what they were.
func TestBuildWithoutDisplayFieldsIsUnchanged(t *testing.T) {
	want := "From: \"Acme, Inc\" <news@shop.example>\r\n" +
		"To: \"Ana\" <ana@x.example>\r\n" +
		"Subject: s\r\n" +
		"Date: -\r\nMessage-ID: -\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: quoted-printable"
	for name, m := range map[string]Message{
		"absent": {To: "Ana <ana@x.example>", Subject: "s", HTML: "x"},
		"empty":  {To: "Ana <ana@x.example>", Subject: "s", HTML: "x", DisplayTo: []string{}, DisplayCc: []string{}},
	} {
		raw, err := envelopeFor(t, m).build()
		require.NoError(t, err)
		assert.Equal(t, want, rawHeader(raw), name)
	}
}

func TestBuildDisplayHeaders(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("Żółć ", 40))
	for name, c := range map[string]struct {
		to, cc         []string
		wantTo, wantCc []string
	}{
		"both":             {[]string{"ana@x.example", "Bo <bo@y.example>"}, []string{"\"Doe, Jo\" <jo@z.example>"}, []string{"ana@x.example", "Bo bo@y.example"}, []string{"Doe, Jo jo@z.example"}},
		"only to":          {[]string{"bo@y.example"}, nil, []string{"bo@y.example"}, nil},
		"only cc":          {nil, []string{"bo@y.example"}, []string{"ana@x.example"}, []string{"bo@y.example"}},
		"cc, To empty":     {[]string{}, []string{"bo@y.example"}, nil, []string{"bo@y.example"}},
		"non-ASCII domain": {[]string{"Jö <j@exämple.de>"}, []string{"k@BÜCHER.example"}, []string{"Jö j@xn--exmple-cua.de"}, []string{"k@xn--bcher-kva.example"}},
		"non-ASCII names":  {[]string{"José Núñez <j@x.example>", "山田太郎 <y@x.example>"}, []string{long + " <z@x.example>"}, []string{"José Núñez j@x.example", "山田太郎 y@x.example"}, []string{long + " z@x.example"}},
		"spaces in name":   {[]string{`"` + strings.Repeat("a   b ", 40) + `c" <s@x.example>`}, nil, []string{strings.Repeat("a   b ", 40) + "c s@x.example"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := envelopeFor(t, Message{To: "ana@x.example", Subject: "s", HTML: "x", DisplayTo: c.to, DisplayCc: c.cc}).build()
			require.NoError(t, err)
			assert.Equal(t, c.wantTo, shown(t, raw, "To"))
			assert.Equal(t, c.wantCc, shown(t, raw, "Cc"))
			for _, line := range strings.Split(rawHeader(raw), "\r\n") {
				// One encoded word is at most 75 characters after "Cc: ".
				assert.LessOrEqual(t, len(line), 80, line)
				assert.NotEmpty(t, strings.TrimSpace(line), "a folded line of only spaces")
				for _, r := range line {
					assert.Less(t, r, rune(128), line)
				}
			}
		})
	}
}

func TestBuildManyDisplayedRecipients(t *testing.T) {
	addrs := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("Person Number %d <person.%d@example.com>", i, i)
		}
		return out
	}
	build := func(to, cc []string) ([]byte, error) {
		return envelopeFor(t, Message{To: "ana@x.example", Subject: "s", HTML: "x", DisplayTo: to, DisplayCc: cc}).build()
	}
	raw, err := build(addrs(30), addrs(20))
	require.NoError(t, err)
	assert.Len(t, shown(t, raw, "To"), 30)
	assert.Len(t, shown(t, raw, "Cc"), 20)
	for _, line := range strings.Split(rawHeader(raw), "\r\n") {
		assert.LessOrEqual(t, len(line), 76, line)
	}
	for name, c := range map[string][2][]string{
		"to alone": {addrs(51), nil}, "together": {addrs(30), addrs(21)}, "cc beside the default to": {nil, addrs(50)},
	} {
		_, err := build(c[0], c[1])
		assert.ErrorIs(t, err, ErrInvalidMessage, name)
		assert.ErrorContains(t, err, "at most 50", name)
	}
}

func TestBuildRejectsBadDisplayAddresses(t *testing.T) {
	for _, v := range []string{
		"a@x.example\r\nBcc: v@y.example", "Name\r\nBcc: v@y.example <a@x.example>", "a@x.example\n", "a@x.example\rX: y",
		"a@x.example, b@y.example", "not-an-address", "", "Group: a@x.example, b@x.example;", strings.Repeat("a", 600) + " <a@x.example>",
		"jörg@x.example", "a@exä_mple.example",
	} {
		for field, m := range map[string]Message{
			"display_to": {DisplayTo: []string{"ok@x.example", v}},
			"display_cc": {DisplayCc: []string{"ok@x.example", v}},
		} {
			m.To, m.Subject, m.HTML = "a@x.example", "s", "x"
			_, err := envelopeFor(t, m).build()
			assert.ErrorIs(t, err, ErrInvalidMessage, "%s %q", field, v)
			assert.ErrorContains(t, err, field, "%q", v)
		}
	}

	// A line break hidden in an encoded word stays encoded.
	raw, err := envelopeFor(t, Message{To: "a@x.example", Subject: "s", HTML: "x", DisplayTo: []string{"=?utf-8?q?A=0D=0ABcc=3A_v=40y.example?= <a@x.example>"}}).build()
	require.NoError(t, err)
	assert.Empty(t, parse(t, raw).Header.Get("Bcc"))
	assert.NotContains(t, string(raw), "\r\nBcc")
}

// Attachments arrive whole, in base64 lines of at most 76 characters.
func TestBuildAttachmentLines(t *testing.T) {
	for _, n := range []int{0, 1, 56, 57, 58, 114, 5000} {
		file := bytes.Repeat([]byte{0xfa, 0x17, 0x03, 0x9c}, n)[:n]
		raw, err := envelopeFor(t, Message{To: "a@x.example", Subject: "s", HTML: "x", Attachments: []Attachment{{Filename: "a.bin", Content: file}}}).build()
		require.NoError(t, err)
		_, part, _ := strings.Cut(string(raw), "filename=a.bin\r\n")
		_, part, _ = strings.Cut(part, "\r\n\r\n")
		encoded, _, _ := strings.Cut(part, "\r\n--")
		lines := strings.Split(strings.TrimSuffix(encoded, "\r\n"), "\r\n")
		for i, line := range lines {
			if i < len(lines)-1 {
				assert.Len(t, line, 76)
			}
			assert.LessOrEqual(t, len(line), 76)
		}
		assert.Equal(t, base64.StdEncoding.EncodeToString(file), strings.Join(lines, ""), n)
	}
}

// startSink runs an SMTP server that records what it receives.
func startSink(t *testing.T, maxBytes int64) (*sink, int64) {
	t.Helper()
	k := &sink{}
	srv := gosmtp.NewServer(k)
	srv.AllowInsecureAuth = true
	srv.MaxMessageBytes = maxBytes
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return k, int64(ln.Addr().(*net.TCPAddr).Port)
}

// fakeSES points the AWS SDK at a local server and records what it gets.
func fakeSES(t *testing.T) func() (dests []string, raw []byte) {
	t.Helper()
	var mu sync.Mutex
	var dests []string
	var raw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ParseForm()
		mu.Lock()
		defer mu.Unlock()
		dests = nil
		for k, v := range r.PostForm {
			if strings.HasPrefix(k, "Destinations.member.") {
				dests = append(dests, v...)
			}
		}
		raw, _ = base64.StdEncoding.DecodeString(r.PostForm.Get("RawMessage.Data"))
		w.Header().Set("Content-Type", "text/xml")
		io.WriteString(w, `<SendRawEmailResponse xmlns="http://ses.amazonaws.com/doc/2010-12-01/"><SendRawEmailResult><MessageId>m1</MessageId></SendRawEmailResult></SendRawEmailResponse>`)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("AWS_ENDPOINT_URL_SES", srv.URL)
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_CONFIG_FILE", "/dev/null")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/dev/null")
	return func() ([]string, []byte) { mu.Lock(); defer mu.Unlock(); return dests, raw }
}

// On every transport the one envelope recipient is To, whatever the headers
// show, and a Bcc recipient's copy says nothing of it.
func TestDisplayFieldsNeverChangeTheEnvelope(t *testing.T) {
	ctx := context.Background()
	message := func(kind Kind) Message {
		return Message{
			OrgID: "org-a", Kind: kind, To: "Hidden Person <hidden@secret.example>", Subject: "s", HTML: "<p>x</p>", Text: "x",
			DisplayTo: []string{"Ana <ana@x.example>", "bo@y.example"}, DisplayCc: []string{"cy@z.example"},
		}
	}
	check := func(t *testing.T, rcpts []string, raw []byte) {
		t.Helper()
		assert.Equal(t, []string{"hidden@secret.example"}, rcpts)
		assert.Equal(t, []string{"Ana ana@x.example", "bo@y.example"}, shown(t, raw, "To"))
		assert.Equal(t, []string{"cy@z.example"}, shown(t, raw, "Cc"))
		for _, secret := range []string{"hidden", "secret.example", "\nbcc"} {
			assert.NotContains(t, strings.ToLower(string(raw)), secret)
		}
	}
	received := func(k *sink) ([]string, []byte) { k.mu.Lock(); defer k.mu.Unlock(); return k.rcpts, k.data }
	platformSMTP := func(t *testing.T, h *pathwayHarness, port int64) {
		for key, value := range map[string]string{"smtp_host": "127.0.0.1", "smtp_port": fmt.Sprint(port), "smtp_user": "outlet", "smtp_password": "smtp-secret"} {
			_, err := h.store.GetDB().Exec(`INSERT INTO platform_settings (key, value_text, category) VALUES (?, ?, 'email')`, key, value)
			require.NoError(t, err)
		}
	}

	t.Run("platform SMTP", func(t *testing.T) {
		h := newPathwayHarness(t)
		k, port := startSink(t, 0)
		platformSMTP(t, h, port)
		require.NoError(t, h.s.Send(ctx, message(KindTransactional)))
		rcpts, raw := received(k)
		check(t, rcpts, raw)
	})
	t.Run("pooled platform SMTP", func(t *testing.T) {
		h := newPathwayHarness(t)
		k, port := startSink(t, 0)
		platformSMTP(t, h, port)
		require.NoError(t, h.s.EnablePool(ctx, 1))
		t.Cleanup(h.s.ClosePool)
		require.NoError(t, h.s.Send(ctx, message(KindTransactional)))
		rcpts, raw := received(k)
		check(t, rcpts, raw)
	})
	t.Run("SMTP relay", func(t *testing.T) {
		h := newPathwayHarness(t)
		var k *sink
		k, h.port = startSink(t, 0)
		h.relay(t, Limits{}, "transactional")
		require.NoError(t, h.s.Send(ctx, message(KindTransactional)))
		rcpts, raw := received(k)
		check(t, rcpts, raw)
	})
	t.Run("mailbox pool", func(t *testing.T) {
		h := newPathwayHarness(t)
		k, port := startSink(t, 0)
		pool, err := h.s.CreatePathway(ctx, "org-a", PathwayInput{Provider: ProviderMailboxes, Kinds: []string{"marketing"}})
		require.NoError(t, err)
		_, err = h.store.GetDB().Exec(`INSERT INTO domain_identities (id, org_id, domain, purpose, pathway_id) VALUES ('d-out', 'org-a', 'getexample.com', 'outreach', ?)`, pool.ID)
		require.NoError(t, err)
		pw, err := h.s.cryptoSvc.EncryptString("smtp-secret")
		require.NoError(t, err)
		_, err = h.store.GetDB().Exec(`INSERT INTO mailboxes (id, org_id, domain_id, email, from_name, smtp_host, smtp_port, smtp_username, smtp_password_enc, imap_host, imap_port, imap_username, imap_password_enc)
			VALUES ('mb', 'org-a', 'd-out', 'sam@getexample.com', 'Sam', '127.0.0.1', ?, 'sam', ?, '127.0.0.1', 1, 'sam', ?)`, port, pw, pw)
		require.NoError(t, err)
		require.NoError(t, h.s.Send(ctx, message(KindMarketing)))
		rcpts, raw := received(k)
		check(t, rcpts, raw)
	})
	t.Run("SES", func(t *testing.T) {
		received := fakeSES(t)
		raw, err := envelopeFor(t, message(KindTransactional)).build()
		require.NoError(t, err)
		h := newPathwayHarness(t)
		env := envelopeFor(t, message(KindTransactional))
		// Both SES routes: a brand's own account, and the platform's.
		key, err := h.s.cryptoSvc.EncryptString("key")
		require.NoError(t, err)
		p, err := h.store.GetPathwayForKind(ctx, db.GetPathwayForKindParams{OrgID: "org-a", Kind: "transactional"})
		require.NoError(t, err)
		p.Provider, p.AwsAccessKeyEnc, p.AwsSecretKeyEnc = ProviderSES, key, key
		require.NoError(t, h.s.deliver(ctx, p, env, raw))
		dests, got := received()
		check(t, dests, got)

		for _, k := range []string{"aws_access_key", "aws_secret_key"} {
			_, err := h.store.GetDB().Exec(`INSERT INTO platform_settings (key, value_encrypted, category) VALUES (?, ?, 'aws')`, k, string(key))
			require.NoError(t, err)
		}
		m := message(KindTransactional)
		m.Subject = "platform"
		require.NoError(t, h.s.Send(ctx, m))
		dests, got = received()
		check(t, dests, got)
		assert.Equal(t, "platform", parse(t, got).Header.Get("Subject"))
	})
}

// A message over its transport's size says so, and is never tried again.
func TestTooLargeForTheTransport(t *testing.T) {
	fakeSES(t)
	cfg := &SESConfig{Region: "us-east-1", AccessKey: "k", SecretKey: "s"}
	require.NoError(t, SendRawEmailViaSES(context.Background(), cfg, "a@a.example", "b@b.example", make([]byte, sesMaxMessage)))
	err := SendRawEmailViaSES(context.Background(), cfg, "a@a.example", "b@b.example", make([]byte, sesMaxMessage+1))
	assert.ErrorIs(t, err, ErrTooLarge)
	assert.ErrorContains(t, err, "at most 10 MB")
	assert.False(t, IsTemporary(err))

	h := newPathwayHarness(t)
	_, h.port = startSink(t, 1000)
	h.relay(t, Limits{}, "transactional")
	err = h.s.Send(context.Background(), Message{OrgID: "org-a", To: "c@x.example", Subject: "s", HTML: strings.Repeat("word ", 2000)})
	assert.ErrorIs(t, err, ErrTooLarge)
	assert.False(t, IsTemporary(err))

	for reply, want := range map[*textproto.Error]bool{
		{Code: 552, Msg: "5.3.4 Message size exceeds fixed limit"}: true,
		{Code: 552, Msg: "message size exceeds maximum"}:           true,
		{Code: 554, Msg: "5.2.3 Message too long"}:                 true,
		{Code: 552, Msg: "5.2.2 Mailbox full"}:                     false,
		{Code: 552, Msg: "5.2.2 Mailbox size limit exceeded"}:      false,
		{Code: 552, Msg: "Mailbox size limit exceeded"}:            false,
		{Code: 552, Msg: "5.2.2 storage size limit reached"}:       false,
		{Code: 552, Msg: "user is over quota size"}:                false,
		{Code: 550, Msg: "5.1.1 No such user"}:                     false,
	} {
		assert.Equal(t, want, errors.Is(smtpFailure(reply), ErrTooLarge), reply.Msg)
	}
}
