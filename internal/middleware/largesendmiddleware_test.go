package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLargeSend(t *testing.T) {
	m := NewLargeSendMiddleware()
	started, finish := make(chan struct{}, 10), make(chan struct{})
	h := m.Handle(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Hold") != "" {
			started <- struct{}{}
			<-finish
		}
	})
	send := func(ctx context.Context, size int64, headers ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/sdk/v1/emails/", strings.NewReader("x"))
		r.ContentLength = size
		for _, name := range headers {
			r.Header.Set(name, "gzip")
		}
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}

	// One more large send than the slots: the last waits its turn.
	done := make(chan int, 10)
	for range maxLargeSends + 1 {
		go func() { done <- send(context.Background(), 8<<20, "X-Hold").Code }()
	}
	for range maxLargeSends {
		<-started
	}
	select {
	case <-started:
		t.Fatal("more large sends ran at once than there are slots")
	case <-time.After(50 * time.Millisecond):
	}

	// A small send doesn't wait; a large or packed one does, and gives up
	// with its request.
	assert.Equal(t, http.StatusOK, send(context.Background(), largeSend).Code)
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	assert.Equal(t, http.StatusTooManyRequests, send(gone, largeSend+1).Code)
	assert.Equal(t, http.StatusTooManyRequests, send(gone, 100, "Content-Encoding").Code)

	// It also gives up once the wait is over, and says so.
	impatient := &LargeSendMiddleware{slots: m.slots, wait: time.Millisecond}
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("x"))
	r.ContentLength = largeSend + 1
	w := httptest.NewRecorder()
	impatient.Handle(func(http.ResponseWriter, *http.Request) { t.Error("sent without a slot") })(w, r)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Equal(t, "30", w.Header().Get("Retry-After"))
	assert.Contains(t, w.Body.String(), `"message":"Not sent: too many`)

	close(finish)
	for range maxLargeSends + 1 {
		require.Equal(t, http.StatusOK, <-done)
	}
	assert.Empty(t, m.slots, "every slot is free again")
}
