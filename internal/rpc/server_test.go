package rpc

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"leaguepingo/internal/appcore"
	"leaguepingo/internal/source"
)

func fixture(t *testing.T) (*httptest.Server, *Server) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	hub := &Hub{}
	runtime := appcore.Open(ctx, t.TempDir(), func() (source.Source, error) { return nil, source.ErrNotConnected }, hub.Publish)
	s := &Server{Runtime: runtime, Hub: hub, Token: strings.Repeat("a", 64), Shutdown: cancel}
	ts := httptest.NewUnstartedServer(nil)
	s.Host = ts.Listener.Addr().String()
	ts.Config.Handler = s.Handler()
	ts.Start()
	t.Cleanup(func() { cancel(); ts.Close(); _ = runtime.Close() })
	return ts, s
}

func TestTransportRejectsUntrustedRequestsAndInvalidArguments(t *testing.T) {
	ts, s := fixture(t)
	for _, test := range []struct {
		name, token, host, origin, path, body string
		status                                int
	}{
		{"missing token", "", s.Host, "", "/api/v1/health", "", 401},
		{"wrong token", "bad", s.Host, "", "/api/v1/health", "", 401},
		{"rebound host", s.Token, "example.com", "", "/api/v1/health", "", 403},
		{"browser origin", s.Token, s.Host, "https://example.com", "/api/v1/health", "", 403},
		{"null origin", s.Token, s.Host, "null", "/api/v1/health", "", 403},
		{"bootstrap", s.Token, s.Host, "", "/api/v1/bootstrap", "", 200},
		{"host diagnostics", s.Token, s.Host, "", "/api/v1/host/status", "", 200},
		{"host token", "", s.Host, "", "/api/v1/host/status", "", 401},
		{"host origin", s.Token, s.Host, "null", "/api/v1/host/status", "", 403},
		{"host refuses post", s.Token, s.Host, "", "/api/v1/host/status", "[]", 404},
		{"snapshot", s.Token, s.Host, "", "/api/v1/rpc/business/Snapshot", "[]", 200},
		{"apply runes disconnected", s.Token, s.Host, "", "/api/v1/rpc/business/ApplyGuideRunes", "[99,[8229,8226,8210,8237,8444,8451,5008,5008,5001]]", 422},
		{"argument count", s.Token, s.Host, "", "/api/v1/rpc/business/Snapshot", "[1]", 422},
		{"argument type", s.Token, s.Host, "", "/api/v1/rpc/business/SetScoutQueue", "[\"420\"]", 422},
		{"companion settings", s.Token, s.Host, "", "/api/v1/rpc/settings/ConfigureCompanion", "[true,false,360]", 200},
		{"bad sidebar width", s.Token, s.Host, "", "/api/v1/rpc/settings/ConfigureCompanion", "[true,false,1000]", 422},
		{"hold settings", s.Token, s.Host, "", "/api/v1/rpc/settings/ConfigureHold", "[false,\"F8\"]", 200},
		{"bad hold key", s.Token, s.Host, "", "/api/v1/rpc/settings/ConfigureHold", "[false,\"F1\"]", 422},
		{"shortcut settings", s.Token, s.Host, "", "/api/v1/rpc/settings/ConfigureShortcut", "[\"Ctrl+Shift+Q\"]", 200},
		{"pinned settings", s.Token, s.Host, "", "/api/v1/rpc/settings/SetOverlayPinned", "[false]", 200},
		{"host geometry", s.Token, s.Host, "", "/api/v1/window/save-bounds", "[true,{\"x\":-1200,\"y\":200,\"width\":1000,\"height\":700}]", 200},
		{"bad host geometry", s.Token, s.Host, "", "/api/v1/window/save-bounds", "[true,{\"width\":28,\"height\":700}]", 422},
		{"bad focus handle", s.Token, s.Host, "", "/api/v1/window/focus-game", "[\"not-a-handle\"]", 422},
		{"focus scoped arguments", s.Token, s.Host, "", "/api/v1/window/focus-game", "[\"0\",0,0,0]", 200},
		{"authorize scoped arguments", s.Token, s.Host, "", "/api/v1/window/authorize-game", "[\"0\",0,0,0]", 200},
		{"authorize missing scope", s.Token, s.Host, "", "/api/v1/window/authorize-game", "[\"1\"]", 422},
		{"authorize bad game", s.Token, s.Host, "", "/api/v1/window/authorize-game", "[\"1\",1,-1,1]", 422},
		{"null argument", s.Token, s.Host, "", "/api/v1/rpc/business/SetScoutQueue", "[null]", 422},
		{"trailing json", s.Token, s.Host, "", "/api/v1/rpc/business/Snapshot", "[] []", 400},
		{"body limit", s.Token, s.Host, "", "/api/v1/rpc/business/Snapshot", strings.Repeat(" ", 65537) + "[]", 400},
		{"no arbitrary method", s.Token, s.Host, "", "/api/v1/rpc/business/Run", "[]", 404},
	} {
		t.Run(test.name, func(t *testing.T) {
			method := "GET"
			if test.body != "" {
				method = "POST"
			}
			r, _ := http.NewRequest(method, ts.URL+test.path, strings.NewReader(test.body))
			r.Host = test.host
			if test.token != "" {
				r.Header.Set("Authorization", "Bearer "+test.token)
			}
			r.Header.Set("Origin", test.origin)
			response, err := ts.Client().Do(r)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			body, _ := io.ReadAll(response.Body)
			if response.StatusCode != test.status {
				t.Fatalf("status %d: %s", response.StatusCode, body)
			}
			if strings.Contains(string(body), s.Token) {
				t.Fatal("token in response")
			}
		})
	}
}

func TestWebsocketAuthenticatesAndRetainsEventOrder(t *testing.T) {
	ts, s := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws/events"
	bad, _, err := websocket.Dial(ctx, url, nil)
	if err == nil {
		bad.CloseNow()
		t.Fatal("unauthenticated socket accepted")
	}
	c, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + s.Token}}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	// subscribe happens during upgrade handling. A transport-ready frame makes
	// the subscription observable before fetching bootstrap or publishing.
	_, _, err = c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.Hub.Publish("engine.snapshot", map[string]int{"revision": 2})
	s.Hub.Publish("guide.state", map[string]int{"revision": 3})
	var previous uint64
	for _, topic := range []string{"engine.snapshot", "guide.state"} {
		_, data, err := c.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var event Event
		if json.Unmarshal(data, &event) != nil || event.Topic != topic || event.Seq <= previous {
			t.Fatalf("bad event: %s", data)
		}
		previous = event.Seq
	}
}

func TestSlowConsumerMustResynchronize(t *testing.T) {
	h := &Hub{}
	c, unsubscribe := h.subscribe()
	defer unsubscribe()
	for i := 0; i < 40; i++ {
		h.Publish("engine.snapshot", i)
	}
	count := 0
	for range c {
		count++
	}
	if count != 32 {
		t.Fatalf("buffer unbounded or dropped silently: %d", count)
	}
	next, closeNext := h.subscribe()
	defer closeNext()
	h.Publish("engine.snapshot", 100)
	<-next // ready
	if event := <-next; event.Seq != 41 {
		t.Fatalf("sequence lost: %d", event.Seq)
	}
}

func TestVoiceControlsPersistThroughBusinessBridge(t *testing.T) {
	_, s := fixture(t)
	cfg := s.Runtime.Service.Info().Voice
	if cfg.Enabled {
		t.Fatal("unexpected automatic opt-in")
	}
	cfg.Enabled = true
	cfg.Volume = 37
	cfg.Item.Enabled = true
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.methods["/api/v1/rpc/business/ConfigureVoice"](t.Context(), []json.RawMessage{data}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.methods["/api/v1/rpc/business/MuteVoice"](t.Context(), []json.RawMessage{json.RawMessage("true")}); err != nil {
		t.Fatal(err)
	}
	cfg.Muted = true
	if s.Runtime.Service.Info().Voice != cfg {
		t.Fatal("settings lost")
	}
	if _, err = s.methods["/api/v1/rpc/business/PreviewVoice"](t.Context(), nil); err == nil {
		t.Fatal("muted preview")
	}
}
