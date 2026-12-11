package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"

	"leaguepingo/internal/appcore"
	"leaguepingo/internal/engine"
	"leaguepingo/internal/lifecycle"
	"leaguepingo/internal/profilelease"
	"leaguepingo/internal/rpc"
	"leaguepingo/internal/source"
)

var version = "0.2.0-dev"
var commit = "sidecar"
var buildTime = "unrecorded"

func main() {
	enableDPIAwareness()
	log.SetOutput(os.Stderr)
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	token := os.Getenv("LP_AUTH_TOKEN")
	_ = os.Unsetenv("LP_AUTH_TOKEN")
	parent, err := strconv.Atoi(os.Getenv("LP_PARENT_PID"))
	if !rpc.ValidToken(token) || err != nil || parent <= 1 || parent != os.Getppid() {
		return errors.New("invalid sidecar launch configuration")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	defer os.Stdin.Close()
	if err := lifecycle.Watch(ctx, parent, os.Stdin, stop); err != nil {
		return err
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return errors.New("cannot resolve settings directory")
	}
	dir = filepath.Join(dir, "LeaguePingo")
	if override := os.Getenv("LP_DATA_DIR"); override != "" {
		if !filepath.IsAbs(override) {
			return errors.New("invalid sidecar data directory")
		}
		dir = override
	}
	lease, err := profilelease.Acquire(dir)
	if err != nil {
		return err
	}
	defer lease.Close()
	hub := &rpc.Hub{}
	var discover engine.Discoverer
	if os.Getenv("LEAGUEPINGO_OFFLINE_SMOKE") == "1" {
		discover = func() (source.Source, error) { return nil, source.ErrNotConnected }
	}
	runtime := appcore.Open(ctx, dir, discover, hub.Publish)
	runtime.Service.WithEnvironment(runtime.Settings, runtime.Service.Info().SettingsWarning, version, commit, buildTime)
	if os.Getenv("LEAGUEPINGO_OFFLINE_SMOKE") != "1" {
		runtime.EnableNative()
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("cannot open local transport")
	}
	defer listener.Close()
	service := &rpc.Server{Runtime: runtime, Hub: hub, Host: listener.Addr().String(), Token: token, Version: version, Shutdown: stop}
	server := &http.Server{Handler: service.Handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, BaseContext: func(net.Listener) context.Context { return ctx }}
	done := make(chan struct{})
	go func() { defer close(done); runtime.Run(ctx) }()
	go func() {
		if serveErr := server.Serve(listener); !errors.Is(serveErr, http.ErrServerClosed) {
			stop()
		}
	}()
	ready := map[string]any{"type": "ready", "port": listener.Addr().(*net.TCPAddr).Port, "pid": os.Getpid(), "protocol": 1}
	if json.NewEncoder(os.Stdout).Encode(ready) != nil {
		stop()
	}
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
	<-done
	return runtime.Close()
}
