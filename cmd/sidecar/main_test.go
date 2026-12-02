package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSidecarHelper(t *testing.T) {
	if os.Getenv("LP_TEST_CHILD") != "1" {
		return
	}
	if run() != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func launch(t *testing.T) (*exec.Cmd, io.WriteCloser, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSidecarHelper$")
	config := t.TempDir()
	cmd.Env = append(os.Environ(), "LP_TEST_CHILD=1", "LEAGUEPINGO_OFFLINE_SMOKE=1", "LP_AUTH_TOKEN="+strings.Repeat("b", 64), "LP_PARENT_PID="+strconv.Itoa(os.Getpid()), "LP_DATA_DIR="+config, "XDG_CONFIG_HOME="+config, "APPDATA="+config, "GORACE=atexit_sleep_ms=0")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = cmd.Process.Kill() })
	line := make(chan string, 1)
	go func() { value, _ := bufio.NewReader(out).ReadString('\n'); line <- value }()
	var ready struct {
		Type                string
		Port, PID, Protocol int
	}
	select {
	case value := <-line:
		if json.Unmarshal([]byte(value), &ready) != nil || ready.Type != "ready" || ready.Port == 0 || ready.PID != cmd.Process.Pid || ready.Protocol != 1 {
			t.Fatalf("bad ready: %q", value)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("handshake timeout")
	}
	return cmd, in, "http://127.0.0.1:" + strconv.Itoa(ready.Port)
}

func TestHandshakeAuthenticationAndEOFExit(t *testing.T) {
	cmd, in, url := launch(t)
	client := &http.Client{Timeout: time.Second}
	response, err := client.Get(url + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatal(response.StatusCode)
	}
	r, _ := http.NewRequest("GET", url+"/api/v1/bootstrap", nil)
	r.Header.Set("Authorization", "Bearer "+strings.Repeat("b", 64))
	response, err = client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatal(response.StatusCode)
	}
	start := time.Now()
	_ = in.Close()
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	select {
	case err := <-exited:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("EOF shutdown exceeded 1 second")
	}
	t.Logf("EOF shutdown: %s", time.Since(start))
}
