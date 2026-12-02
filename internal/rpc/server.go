package rpc

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"leaguepingo/internal/windowstate"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"
	"leaguepingo/internal/appcore"
	"leaguepingo/internal/apperrors"
)

type Handler func(context.Context, []json.RawMessage) (any, error)

type Server struct {
	Runtime  *appcore.Runtime
	Hub      *Hub
	Token    string
	Host     string
	Version  string
	Shutdown func()
	methods  map[string]Handler
}

func ValidToken(token string) bool {
	if len(token) != 64 {
		return false
	}
	b, err := hex.DecodeString(token)
	return err == nil && len(b) == 32
}

func (s *Server) Handler() http.Handler {
	s.methods = businessMethods(s.Runtime.Service)
	for path, handler := range settingsMethods(s.Runtime.Service) {
		s.methods[path] = handler
	}
	for path, handler := range hostSettingsMethods(s.Runtime) {
		s.methods[path] = handler
	}
	for path, handler := range measurementMethods(s.Runtime.Service) {
		s.methods[path] = handler
	}
	s.methods["/api/v1/rpc/diagnostics/ExportDiagnostics"] = func(ctx context.Context, args []json.RawMessage) (any, error) {
		if err := decodeArgs(args); err != nil {
			return nil, err
		}
		return s.Runtime.ExportDiagnostics()
	}
	s.methods["/api/v1/window/save-bounds"] = windowBoundsMethod(s.Runtime)
	s.methods["/api/v1/window/focus-game"] = func(ctx context.Context, args []json.RawMessage) (any, error) {
		var own string
		if err := decodeArgs(args, &own); err != nil {
			return nil, err
		}
		handle, err := strconv.ParseUint(own, 10, 64)
		if err != nil {
			return nil, apperrors.New(apperrors.InvalidResponse)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return windowstate.FocusGame(uintptr(handle)), nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Production Electron requests are made by its main process, without Origin.
		// Renderer pages use the preload bridge and never receive the token.
		if r.Host != s.Host || r.Header.Get("Origin") != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !ValidToken(s.Token) || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.Token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		s.route(w, r)
	})
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/health":
		writeJSON(w, map[string]any{"protocol": 1, "version": s.Version, "status": "ready"})
	case "GET /api/v1/bootstrap":
		writeJSON(w, s.Runtime.Bootstrap())
	case "GET /ws/events":
		s.events(w, r)
	case "POST /api/v1/lifecycle/shutdown":
		writeJSON(w, map[string]bool{"stopping": true})
		s.Shutdown()
	default:
		s.call(w, r)
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func decodeArgs(raw []json.RawMessage, values ...any) error {
	if len(raw) != len(values) {
		return apperrors.New(apperrors.InvalidResponse)
	}
	for i, value := range values {
		if string(raw[i]) == "null" {
			return apperrors.New(apperrors.InvalidResponse)
		}
		if err := json.Unmarshal(raw[i], value); err != nil {
			return apperrors.New(apperrors.InvalidResponse)
		}
	}
	return nil
}

func (s *Server) call(w http.ResponseWriter, r *http.Request) {
	method := s.methods[r.URL.Path]
	if r.Method != http.MethodPost || method == nil {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	defer r.Body.Close()
	var args []json.RawMessage
	decoder := json.NewDecoder(r.Body)
	if decoder.Decode(&args) != nil || !errors.Is(decoder.Decode(new(any)), io.EOF) {
		http.Error(w, "invalid arguments", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 190*time.Second)
	defer cancel()
	result, err := method(ctx, args)
	if err != nil {
		apperrors.Present(&err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		writeJSON(w, apperrors.Normalize(err, apperrors.Unexpected))
		return
	}
	writeJSON(w, result)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(r.Context())
	events, unsubscribe := s.Hub.subscribe()
	defer unsubscribe()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				_ = conn.Close(websocket.StatusPolicyViolation, "resynchronize")
				return
			}
			data, _ := json.Marshal(event)
			writeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err = conn.Write(writeCtx, websocket.MessageText, data)
			cancel()
			if err != nil {
				return
			}
		}
	}
}
