package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadConfigDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	data := `{"targets":[{"name":"Example","url":"https://example.com"}]}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IntervalSeconds != 60 || cfg.TimeoutSeconds != 10 {
		t.Fatalf("defaults not applied: %+v", cfg)
	}
	if len(cfg.Targets[0].ExpectedStatus) != 1 || cfg.Targets[0].ExpectedStatus[0] != 200 {
		t.Fatal("expected status default not applied")
	}
}

func TestLoadConfigRejectsUnsafeURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"targets":[{"name":"Bad","url":"file:///etc/passwd"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err == nil {
		t.Fatal("expected invalid URL to be rejected")
	}
}

func TestContainsInt(t *testing.T) {
	if !containsInt([]int{200, 204}, 204) || containsInt([]int{200}, 500) {
		t.Fatal("containsInt returned the wrong result")
	}
}

func TestBuildEmailMessageIsMultipart(t *testing.T) {
	message, err := buildEmailMessage("monitor@example.com", []string{"owner@example.com"}, "[TEST] Monitor", "Plain fallback", "<strong>HTML alert</strong>")
	if err != nil {
		t.Fatal(err)
	}
	got := string(message)
	for _, wanted := range []string{"Content-Type: multipart/alternative", "Content-Type: text/plain", "Content-Type: text/html", "Plain fallback", "HTML alert"} {
		if !strings.Contains(got, wanted) {
			t.Fatalf("message missing %q", wanted)
		}
	}
}

func TestRenderAlertHTMLEscapesValues(t *testing.T) {
	state := TargetState{Name: `<script>alert("x")</script>`, URL: "https://example.com/?a=1&b=2", Status: "down", Detail: "HTTP 500", LastChecked: time.Now()}
	got := renderAlertHTML("DOWN", "Example", "Example Monitor", state, "Failed")
	if strings.Contains(got, "<script>") {
		t.Fatal("unescaped target name in HTML email")
	}
	if !strings.Contains(got, "Service unavailable") || !strings.Contains(got, "#dc2626") {
		t.Fatal("down styling is missing")
	}
}

func TestFormatEmailAddress(t *testing.T) {
	got := formatEmailAddress("Example Monitor", "monitor@example.com")
	if got != `"Example Monitor" <monitor@example.com>` {
		t.Fatalf("unexpected From header: %s", got)
	}
}

func TestPendingReturnsToUpOnSuccessBeforeFailureThreshold(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	target := Target{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}
	app := &App{
		cfg:       Config{FailuresBeforeAlert: 3, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{target}},
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
	}

	app.check(target)
	app.check(target)

	app.mu.RLock()
	defer app.mu.RUnlock()
	state := app.states[target.Name]
	if state == nil {
		t.Fatal("expected target state")
	}
	if state.Status != "up" {
		t.Fatalf("expected up after success from pending, got %q", state.Status)
	}
	if state.ConsecutiveFail != 0 || state.ConsecutiveOK != 1 {
		t.Fatalf("unexpected counters: fail=%d ok=%d", state.ConsecutiveFail, state.ConsecutiveOK)
	}
}

func TestFailuresTransitionFromPendingToDownAtThreshold(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	target := Target{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}
	app := &App{
		cfg:       Config{FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{target}},
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
	}

	app.check(target)
	app.mu.RLock()
	first := *app.states[target.Name]
	app.mu.RUnlock()
	if first.Status != "pending" {
		t.Fatalf("expected pending after first failure, got %q", first.Status)
	}

	app.check(target)
	app.mu.RLock()
	defer app.mu.RUnlock()
	second := app.states[target.Name]
	if second.Status != "down" {
		t.Fatalf("expected down at failure threshold, got %q", second.Status)
	}
	if second.StateAlertPending != "DOWN" {
		t.Fatalf("expected pending DOWN alert, got %q", second.StateAlertPending)
	}
}

func TestRecoveryTransitionsFromDownToUpAfterSuccessThreshold(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	target := Target{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}
	app := &App{
		cfg:       Config{FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{target}},
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
	}

	app.check(target) // pending
	app.check(target) // down

	app.mu.Lock()
	app.states[target.Name].DownAlertSent = true
	app.states[target.Name].StateAlertPending = ""
	app.mu.Unlock()

	app.check(target) // success 1
	app.mu.RLock()
	third := *app.states[target.Name]
	app.mu.RUnlock()
	if third.Status != "down" {
		t.Fatalf("expected still down before recovery threshold, got %q", third.Status)
	}

	app.check(target) // success 2 -> up
	app.mu.RLock()
	defer app.mu.RUnlock()
	fourth := app.states[target.Name]
	if fourth.Status != "up" {
		t.Fatalf("expected up at recovery threshold, got %q", fourth.Status)
	}
	if fourth.StateAlertPending != "RECOVERED" {
		t.Fatalf("expected pending RECOVERED alert, got %q", fourth.StateAlertPending)
	}
}

func TestSendMailRejectsUnsupportedTLSMode(t *testing.T) {
	app := &App{
		cfg: Config{EmailDisplayName: "Example Monitor"},
		smtp: SMTPConfig{
			Host:    "smtp.example.com",
			Port:    "587",
			TLSMode: "none",
			From:    "monitor@example.com",
			To:      []string{"owner@example.com"},
		},
	}

	err := app.sendMail("Subject", "text", "<p>text</p>")
	if err == nil || !strings.Contains(err.Error(), "unsupported SMTP_TLS mode") {
		t.Fatalf("expected unsupported TLS mode error, got %v", err)
	}
}

func TestSendMailBoundsSMTPHandshakeDuration(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		time.Sleep(500 * time.Millisecond)
	}()

	originalDialTimeout := smtpDialTimeout
	originalSessionTimeout := smtpSessionTimeout
	smtpDialTimeout = 2 * time.Second
	smtpSessionTimeout = 100 * time.Millisecond
	defer func() {
		smtpDialTimeout = originalDialTimeout
		smtpSessionTimeout = originalSessionTimeout
	}()

	host, port, splitErr := net.SplitHostPort(ln.Addr().String())
	if splitErr != nil {
		t.Fatal(splitErr)
	}
	app := &App{
		cfg: Config{EmailDisplayName: "Example Monitor"},
		smtp: SMTPConfig{
			Host:    host,
			Port:    port,
			TLSMode: "starttls",
			From:    "monitor@example.com",
			To:      []string{"owner@example.com"},
		},
	}

	start := time.Now()
	err = app.sendMail("Subject", "text", "<p>text</p>")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("expected bounded SMTP session timeout, took %s", time.Since(start))
	}
	<-done
}
