package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// slowBody sends its bytes a little at a time.
type slowBody struct{ left int }

func (b *slowBody) Read(p []byte) (int, error) {
	if b.left == 0 {
		return 0, io.EOF
	}
	time.Sleep(50 * time.Millisecond)
	b.left--
	return copy(p, bytes.Repeat([]byte("x"), 1000)), nil
}

// An API send outlives the HTTPS server's read and write timeouts, through
// its middlewares and over HTTP/1 and HTTP/2; another path keeps them.
func TestSendDeadline(t *testing.T) {
	for _, h2 := range []bool{false, true} {
		srv := httptest.NewUnstartedServer(Gzip(CacheControl(SendDeadline(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n, err := io.Copy(io.Discard, r.Body)
			if err != nil || n != 10000 {
				w.WriteHeader(http.StatusBadRequest)
			}
		})))))
		srv.Config.ReadTimeout = 200 * time.Millisecond
		srv.Config.WriteTimeout = 200 * time.Millisecond
		srv.EnableHTTP2 = h2
		srv.StartTLS()
		t.Cleanup(srv.Close)

		post := func(path string) (int, error) {
			res, err := srv.Client().Post(srv.URL+path, "application/json", &slowBody{left: 10})
			if err != nil {
				return 0, err
			}
			defer res.Body.Close()
			return res.StatusCode, nil
		}
		for _, path := range []string{"/sdk/v1/emails", "/sdk/v1/emails/"} {
			code, err := post(path)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, code)
		}
		code, err := post("/sdk/v1/contacts")
		assert.True(t, err != nil || code != http.StatusOK, "another path keeps the server's timeouts")
	}
}
