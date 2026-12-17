package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/outlet-sh/outlet/internal/errorx"

	"github.com/zeromicro/go-zero/rest/httpx"
)

const (
	// largeSend is the request size, in bytes, from which an API send waits
	// its turn. A smaller one never waits.
	largeSend = 1 << 20
	// maxLargeSends is how many large sends run at once. Each holds several
	// copies of its attachments, tens of MB in all for the largest request.
	maxLargeSends = 3
	// largeSendWait is how long a large send waits for its turn. It leaves
	// half the route's timeout (120s, in outlet.api) for the send itself, so
	// an email is not reported as timed out after it went.
	largeSendWait = 60 * time.Second
)

// LargeSendMiddleware bounds the memory of API sends with attachments by
// running only a few at once. It comes before the request's JSON is read.
type LargeSendMiddleware struct {
	slots chan struct{}
	wait  time.Duration
}

// NewLargeSendMiddleware creates the middleware.
func NewLargeSendMiddleware() *LargeSendMiddleware {
	return &LargeSendMiddleware{slots: make(chan struct{}, maxLargeSends), wait: largeSendWait}
}

// Handle makes a large send wait for a free slot, and answers 429 when none
// frees in time: a 5xx would count against the route's circuit breaker.
func (m *LargeSendMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// A gzip body's Content-Length is not the size it unpacks to.
		if r.ContentLength <= largeSend && !strings.Contains(r.Header.Get("Content-Encoding"), "gzip") {
			next(w, r)
			return
		}

		timeout := time.NewTimer(m.wait)
		defer timeout.Stop()
		select {
		case m.slots <- struct{}{}:
			defer func() { <-m.slots }()
			next(w, r)
			return
		case <-timeout.C:
		case <-r.Context().Done():
		}
		w.Header().Set("Retry-After", "30")
		httpx.WriteJson(w, http.StatusTooManyRequests, errorx.ErrorResponse{
			Code:    http.StatusTooManyRequests,
			Message: "Not sent: too many emails with large attachments are being sent at once. Try again in 30 seconds.",
		})
	}
}
