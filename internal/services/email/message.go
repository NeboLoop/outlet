package email

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/idna"
)

// Message is one outbound email. Every email Outlet sends, transactional or
// marketing, goes through Service.Send with a Message.
type Message struct {
	// OrgID is the brand sending the email. Empty for platform mail such as
	// password resets.
	OrgID string

	// Kind decides the route. Outreach (cold email) goes only through the
	// mailbox named by MailboxID, never through SES or any other provider;
	// transactional and marketing go through the brand's provider.
	Kind      Kind
	MailboxID string

	// From and Reply-To. Empty fields fall back to the brand's settings, then
	// the platform's.
	FromName  string
	FromEmail string
	ReplyTo   string

	// To is the one recipient. The envelope is always To, never a header.
	To      string
	Subject string
	HTML    string
	Text    string // plain-text alternative; always send one when available

	// DisplayTo and DisplayCc set only what the To and Cc headers show, for a
	// group email sent one recipient at a time; nothing is delivered to them.
	// Without DisplayTo (nil) the To header shows To. An empty, non-nil
	// DisplayTo beside a DisplayCc means the group has no To recipients, and
	// the message then has no To header. A Bcc recipient's copy names To in
	// neither.
	DisplayTo []string
	DisplayCc []string

	Attachments []Attachment

	// Threading: a reply carries the Message-ID it answers in InReplyTo and
	// the thread's IDs in References, so mail clients keep one conversation.
	// MessageID, when set, is used instead of a generated one. All three are
	// bare IDs or <id> forms; a line break is refused.
	MessageID  string
	InReplyTo  string
	References string

	// ListUnsubscribe adds an RFC 2369 List-Unsubscribe header. An https URL
	// also gets RFC 8058's List-Unsubscribe-Post, and must accept a POST with
	// the body "List-Unsubscribe=One-Click"; a mailto: address asks for a
	// reply instead (one-to-one outreach). Set it on marketing mail only.
	ListUnsubscribe string
}

// Kind is what an email is, which decides how it is sent.
type Kind string

const (
	KindTransactional Kind = "" // the default
	KindMarketing     Kind = "marketing"
	KindOutreach      Kind = "outreach"
)

// ErrInvalidMessage wraps every validation failure, so callers can tell a bad
// request from a delivery failure.
var ErrInvalidMessage = errors.New("invalid message")

// ErrTooLarge means the built message is larger than its transport accepts.
var ErrTooLarge = errors.New("the message is too large")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidMessage, fmt.Sprintf(format, args...))
}

// angleID writes a message ID in its <id> form.
func angleID(id string) string { return "<" + strings.Trim(id, "<> ") + ">" }

// parseSingleAddress accepts exactly one address, with or without a display name.
func parseSingleAddress(field, value string) (*mail.Address, error) {
	if strings.ContainsAny(value, "\r\n") {
		return nil, invalid("%s contains a line break", field)
	}
	addr, err := mail.ParseAddress(value)
	if err != nil {
		return nil, invalid("%s %q is not a valid email address", field, value)
	}
	return addr, nil
}

const (
	// maxDisplayed caps the addresses the To and Cc headers show together:
	// SES takes up to 50 recipients across a message's headers.
	maxDisplayed = 50
	// maxDisplayAddress caps one shown address, name included, so no header
	// line can pass the 998-character limit.
	maxDisplayAddress = 512
)

// parseDisplayed validates the addresses a header shows, each as To is. Every
// recipient's copy carries them, and no transport here uses SMTPUTF8, so they
// are kept to ASCII: a domain in Punycode, and no other local part.
func parseDisplayed(field string, values []string) ([]*mail.Address, error) {
	if len(values) > maxDisplayed {
		return nil, invalid("%s has %d addresses; To and Cc can show at most %d together", field, len(values), maxDisplayed)
	}
	addrs := make([]*mail.Address, 0, len(values))
	for _, v := range values {
		if len(v) > maxDisplayAddress {
			return nil, invalid("%s has an address longer than %d characters", field, maxDisplayAddress)
		}
		addr, err := parseSingleAddress(field, v)
		if err != nil {
			return nil, err
		}
		if strings.ContainsFunc(addr.Address, func(r rune) bool { return r > unicode.MaxASCII }) {
			local, domain, _ := cutAt(addr.Address)
			if domain, err = idna.Lookup.ToASCII(domain); err != nil {
				return nil, invalid("%s %q is not a valid email address", field, v)
			}
			addr.Address = local + "@" + domain
			if strings.ContainsFunc(local, func(r rune) bool { return r > unicode.MaxASCII }) {
				return nil, invalid("%s %q has characters before the @ that can't be shown in an email; use letters without accents, digits and symbols", field, v)
			}
		}
		addrs = append(addrs, addr)
	}
	return addrs, nil
}

// addressList writes addresses as the value of the named header, encoding
// names and folding at spaces so lines stay within 76 characters where they
// can (RFC 5322 2.2.3: unfolding gives the same text back).
func addressList(name string, addrs []*mail.Address) string {
	list := make([]string, len(addrs))
	for i, a := range addrs {
		list[i] = a.String()
	}
	var b strings.Builder
	line := len(name) + len(": ")
	words := strings.Split(strings.Join(list, ", "), " ")
	for i, word := range words {
		if i > 0 {
			// An empty word is a run of spaces in a name. Folding there could
			// leave spaces at a line's end, which readers drop.
			if word != "" && words[i-1] != "" && line+1+len(word) > 76 {
				b.WriteString("\r\n")
				line = 0
			}
			b.WriteByte(' ')
			line++
		}
		b.WriteString(word)
		line += len(word)
	}
	return b.String()
}

// envelope is a Message with its addresses resolved and validated.
type envelope struct {
	from    *mail.Address
	replyTo *mail.Address // nil when none
	to      *mail.Address
	msg     Message
}

func (e envelope) domain() string {
	at := strings.LastIndex(e.from.Address, "@")
	return e.from.Address[at+1:]
}

func (e envelope) recipientDomain() string {
	at := strings.LastIndex(e.to.Address, "@")
	return strings.ToLower(e.to.Address[at+1:])
}

// build renders the message as RFC 5322 bytes. The body is HTML alone, or
// multipart/alternative (text + HTML) when there is a text part, wrapped in
// multipart/mixed when there are attachments.
func (e envelope) build() ([]byte, error) {
	m := e.msg
	if strings.ContainsAny(m.Subject, "\r\n") {
		return nil, invalid("subject contains a line break")
	}
	if strings.ContainsAny(m.ListUnsubscribe, "\r\n<>") {
		return nil, invalid("unsubscribe URL contains invalid characters")
	}

	displayTo, err := parseDisplayed("display_to", m.DisplayTo)
	if err != nil {
		return nil, err
	}
	displayCc, err := parseDisplayed("display_cc", m.DisplayCc)
	if err != nil {
		return nil, err
	}
	// To shows the recipient unless display_to says otherwise; an empty
	// display_to beside a display_cc says To is empty.
	noTo := m.DisplayTo != nil && len(displayTo) == 0 && len(displayCc) > 0
	shown := len(displayTo) + len(displayCc)
	if len(displayTo) == 0 && !noTo {
		shown++
	}
	if shown > maxDisplayed {
		return nil, invalid("To and Cc would show %d addresses; they can show at most %d together", shown, maxDisplayed)
	}

	var h bytes.Buffer
	header := func(name, value string) { fmt.Fprintf(&h, "%s: %s\r\n", name, value) }
	header("From", e.from.String())
	switch {
	case len(displayTo) > 0:
		header("To", addressList("To", displayTo))
	case !noTo:
		header("To", e.to.String())
	}
	if len(displayCc) > 0 {
		header("Cc", addressList("Cc", displayCc))
	}
	if e.replyTo != nil {
		header("Reply-To", e.replyTo.String())
	}
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", time.Now().Format(time.RFC1123Z))
	for _, v := range []string{m.MessageID, m.InReplyTo, m.References} {
		if strings.ContainsAny(v, "\r\n") {
			return nil, invalid("threading header contains a line break")
		}
	}
	if id := strings.TrimSpace(m.MessageID); id != "" {
		header("Message-ID", angleID(id))
	} else {
		header("Message-ID", fmt.Sprintf("<%s@%s>", randomID(), e.domain()))
	}
	if v := strings.TrimSpace(m.InReplyTo); v != "" {
		header("In-Reply-To", angleID(v))
	}
	if v := strings.TrimSpace(m.References); v != "" {
		refs := strings.Fields(v)
		for i, r := range refs {
			refs[i] = angleID(r)
		}
		header("References", strings.Join(refs, " "))
	}
	if m.ListUnsubscribe != "" {
		header("List-Unsubscribe", "<"+m.ListUnsubscribe+">")
		if strings.HasPrefix(m.ListUnsubscribe, "https://") {
			header("List-Unsubscribe-Post", "List-Unsubscribe=One-Click")
		}
	}
	header("MIME-Version", "1.0")

	var body bytes.Buffer
	contentType, err := writeBody(&body, m)
	if err != nil {
		return nil, err
	}
	header("Content-Type", contentType)
	if !strings.HasPrefix(contentType, "multipart/") {
		header("Content-Transfer-Encoding", "quoted-printable")
	}
	h.WriteString("\r\n")
	h.Grow(body.Len())
	h.Write(body.Bytes())
	return h.Bytes(), nil
}

// writeBody writes the body and returns its Content-Type.
func writeBody(w *bytes.Buffer, m Message) (string, error) {
	if len(m.Attachments) == 0 {
		return writeAlternative(w, m)
	}

	mixed := multipart.NewWriter(w)
	var inner bytes.Buffer
	innerType, err := writeAlternative(&inner, m)
	if err != nil {
		return "", err
	}
	partHeader := textproto.MIMEHeader{"Content-Type": {innerType}}
	if !strings.HasPrefix(innerType, "multipart/") {
		partHeader.Set("Content-Transfer-Encoding", "quoted-printable")
	}
	part, err := mixed.CreatePart(partHeader)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(inner.Bytes()); err != nil {
		return "", err
	}

	// One allocation for the attachments, which can be megabytes: 57 bytes make
	// a line of 78, and each part has its own headers.
	size := 0
	for _, a := range m.Attachments {
		size += len(a.Content)/57*78 + 1024
	}
	w.Grow(size)

	for _, a := range m.Attachments {
		if strings.ContainsAny(a.Filename+a.ContentType, "\r\n\"") {
			return "", invalid("attachment %q has an invalid name or type", a.Filename)
		}
		ct := a.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		part, err := mixed.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {ct},
			"Content-Transfer-Encoding": {"base64"},
			"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": a.Filename})},
		})
		if err != nil {
			return "", err
		}
		// RFC 2045 caps base64 lines at 76 characters, which hold 57 bytes.
		line := make([]byte, 0, 78)
		for chunk := range slices.Chunk(a.Content, 57) {
			line = append(base64.StdEncoding.AppendEncode(line[:0], chunk), "\r\n"...)
			if _, err := part.Write(line); err != nil {
				return "", err
			}
		}
	}
	if err := mixed.Close(); err != nil {
		return "", err
	}
	return "multipart/mixed; boundary=" + mixed.Boundary(), nil
}

// writeAlternative writes HTML alone, or text and HTML as multipart/alternative.
// Parts are quoted-printable so long lines never break the 998-character limit.
func writeAlternative(w *bytes.Buffer, m Message) (string, error) {
	const htmlType = "text/html; charset=UTF-8"
	if m.Text == "" {
		return htmlType, writeQP(w, m.HTML)
	}
	if m.HTML == "" {
		return "text/plain; charset=UTF-8", writeQP(w, m.Text)
	}

	alt := multipart.NewWriter(w)
	for _, p := range []struct{ contentType, content string }{
		{"text/plain; charset=UTF-8", m.Text},
		{htmlType, m.HTML},
	} {
		part, err := alt.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {p.contentType},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return "", err
		}
		qp := quotedprintable.NewWriter(part)
		if _, err := io.WriteString(qp, p.content); err != nil {
			return "", err
		}
		if err := qp.Close(); err != nil {
			return "", err
		}
	}
	if err := alt.Close(); err != nil {
		return "", err
	}
	return "multipart/alternative; boundary=" + alt.Boundary(), nil
}

func writeQP(w io.Writer, s string) error {
	qp := quotedprintable.NewWriter(w)
	if _, err := io.WriteString(qp, s); err != nil {
		return err
	}
	return qp.Close()
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
