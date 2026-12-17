package middleware

import (
	"net/http"
	"strings"
	"time"
)

// Unbounded lifts the server's write deadline for this one response, so a
// download of any size finishes: a download has no time limit. Its route must
// also have no go-zero timeout (rest.WithTimeout(0)), which would otherwise
// buffer the whole response and cut it off.
func Unbounded(w http.ResponseWriter) error {
	return http.NewResponseController(w).SetWriteDeadline(time.Time{})
}

// sendDeadline is how long one API send may take on the HTTPS server: a
// little more than its route's own timeout in outlet.api (120s), so the route
// answers first.
const sendDeadline = 130 * time.Second

// SendDeadline gives POST /sdk/v1/emails the time to receive its attachments
// and hand the email to the mail server. The HTTPS server's own read and write
// timeouts would cut a large send off. Every other request keeps them.
func SendDeadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.TrimSuffix(r.URL.Path, "/") == "/sdk/v1/emails" {
			rc, deadline := http.NewResponseController(w), time.Now().Add(sendDeadline)
			// A writer without deadlines has none to lift.
			_ = rc.SetReadDeadline(deadline)
			_ = rc.SetWriteDeadline(deadline)
		}
		next.ServeHTTP(w, r)
	})
}
