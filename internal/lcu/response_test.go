package lcu

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLocalResponseBounds(t *testing.T) {
	const limit = 8 << 20
	var followed atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
		case "/unexpected":
			followed.Store(true)
		case "/exact":
			io.WriteString(w, strings.Repeat("a", limit))
		case "/over":
			io.WriteString(w, strings.Repeat("a", limit+1))
		}
	}))
	defer server.Close()
	c := NewClient(Credentials{Port: server.Listener.Addr().(*net.TCPAddr).Port})
	defer c.HTTP.CloseIdleConnections()
	if data, err := c.Get(context.Background(), "/redirect"); err == nil || data != nil || followed.Load() {
		t.Fatal("redirect not rejected at source")
	}
	if data, err := c.Get(context.Background(), "/exact"); err != nil || len(data) != limit {
		t.Fatal("valid boundary rejected")
	}
	if data, err := c.Get(context.Background(), "/over"); err == nil || data != nil {
		t.Fatal("oversized response returned")
	}
}
