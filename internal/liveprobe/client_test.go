package liveprobe

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClientFixedLoopbackAndRedirectRejection(t *testing.T) {
	c := NewClient()
	defer c.Close()
	tr := c.http.Transport.(*http.Transport)
	if tr.Proxy != nil || !tr.TLSClientConfig.InsecureSkipVerify || c.http.Timeout != 800*time.Millisecond {
		t.Fatal("transport guard changed")
	}
	calls := 0
	c.http.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.URL.String() != endpoint || len(r.Header) != 0 {
			t.Fatal("unexpected request")
		}
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://example.com/PRIVATE"}}, Body: io.NopCloser(strings.NewReader("PRIVATE-BODY"))}, nil
	})
	if _, err := c.Read(context.Background()); err == nil || strings.Contains(err.Error(), "PRIVATE") || calls != 1 {
		t.Fatal("redirect followed or error leaked")
	}
}

func TestClientSizeAndErrorsStayBounded(t *testing.T) {
	for _, body := range []string{fixture, strings.Repeat("x", maxBody+1)} {
		c := NewClient()
		c.http.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		_, err := c.Read(context.Background())
		c.Close()
		if (len(body) > maxBody) != (err != nil) {
			t.Fatal("size limit")
		}
	}
	c := NewClient()
	defer c.Close()
	c.http.Transport = transportFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("PRIVATE-NETWORK") })
	if _, err := c.Read(context.Background()); err == nil || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("raw error escaped")
	}
}
