package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func TestUndeliveredDownAlertIsClearedWhenChecksRecoverBeforeThreshold(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	var notifyCalls int
	var downBodies []string
	app := &App{
		cfg:       Config{SiteName: "Example", EmailDisplayName: "Example Monitor", FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}}},
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
		mailer: func(_ string, textBody, _ string) error {
			notifyCalls++
			downBodies = append(downBodies, textBody)
			return errors.New("smtp down")
		},
	}

	target := app.cfg.Targets[0]
	app.check(target) // pending
	app.check(target) // down, down notify fails
	app.check(target) // success before recovery threshold; stale down pending should clear

	if notifyCalls != 1 {
		t.Fatalf("expected one DOWN notify attempt before success, got %d", notifyCalls)
	}
	if strings.Contains(downBodies[0], "failed 0 consecutive checks") || strings.Contains(downBodies[0], "HTTP 200") {
		t.Fatalf("down alert body should describe failure details, got: %q", downBodies[0])
	}

	app.mu.RLock()
	defer app.mu.RUnlock()
	state := app.states[target.Name]
	if state.StateAlertPending != "" {
		t.Fatalf("expected stale DOWN pending alert cleared after success, got %q", state.StateAlertPending)
	}
	if state.Status != "down" {
		t.Fatalf("expected to remain down until recovery threshold, got %q", state.Status)
	}
	if state.ConsecutiveFail != 0 || state.ConsecutiveOK != 1 {
		t.Fatalf("unexpected counters after first success from down: fail=%d ok=%d", state.ConsecutiveFail, state.ConsecutiveOK)
	}
}

func TestContinuedFailuresRetryDownUntilAcknowledged(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	var notifyCalls int
	var bodies []string
	app := &App{
		cfg:       Config{SiteName: "Example", EmailDisplayName: "Example Monitor", FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}}},
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
		mailer: func(_ string, textBody, _ string) error {
			notifyCalls++
			bodies = append(bodies, textBody)
			if notifyCalls == 1 {
				return errors.New("smtp temporary failure")
			}
			return nil
		},
	}

	target := app.cfg.Targets[0]
	app.check(target) // pending
	app.check(target) // down, first notify fails
	app.check(target) // continued failure, retry succeeds and acks
	app.check(target) // continued failure, no duplicate down alert

	if notifyCalls != 2 {
		t.Fatalf("expected two DOWN notify attempts (retry once), got %d", notifyCalls)
	}
	for i, body := range bodies {
		if strings.Contains(body, "HTTP 200") || strings.Contains(body, "failed 0 consecutive checks") {
			t.Fatalf("unexpected contradictory DOWN body at attempt %d: %q", i+1, body)
		}
	}

	app.mu.RLock()
	defer app.mu.RUnlock()
	state := app.states[target.Name]
	if state.StateAlertPending != "" {
		t.Fatalf("expected DOWN pending alert cleared after successful send, got %q", state.StateAlertPending)
	}
	if !state.DownAlertSent {
		t.Fatal("expected DownAlertSent after successful DOWN notification")
	}
}

func TestRecoveryAlertRequiresDeliveredDownAlert(t *testing.T) {
	for _, tc := range []struct {
		name                string
		deliverDown         bool
		wantRecoveredNotify bool
	}{
		{name: "delivered-down-sends-recovered", deliverDown: true, wantRecoveredNotify: true},
		{name: "undelivered-down-does-not-send-recovered", deliverDown: false, wantRecoveredNotify: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if calls.Add(1) <= 2 {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			var notifyBodies []string
			app := &App{
				cfg:       Config{SiteName: "Example", EmailDisplayName: "Example Monitor", FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}}},
				client:    server.Client(),
				states:    map[string]*TargetState{},
				stateFile: filepath.Join(t.TempDir(), "state.json"),
				mailer: func(_ string, textBody, _ string) error {
					notifyBodies = append(notifyBodies, textBody)
					if strings.Contains(textBody, "failed") && !tc.deliverDown {
						return errors.New("smtp down")
					}
					return nil
				},
			}

			target := app.cfg.Targets[0]
			app.check(target) // pending
			app.check(target) // down
			app.check(target) // success #1
			app.check(target) // success #2 reaches recovery threshold

			recoveredCount := 0
			for _, body := range notifyBodies {
				if strings.Contains(body, "recovered after") {
					recoveredCount++
				}
			}
			if tc.wantRecoveredNotify && recoveredCount != 1 {
				t.Fatalf("expected recovered notify once, got %d", recoveredCount)
			}
			if !tc.wantRecoveredNotify && recoveredCount != 0 {
				t.Fatalf("expected no recovered notify, got %d", recoveredCount)
			}
		})
	}
}

func TestPendingDownAlertRetriesAfterRestartDuringContinuedFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	stateFile := filepath.Join(t.TempDir(), "state.json")
	target := Target{Name: "Example", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}
	cfg := Config{SiteName: "Example", EmailDisplayName: "Example Monitor", FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{target}}

	app1 := &App{
		cfg:       cfg,
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: stateFile,
		mailer: func(_ string, _ string, _ string) error {
			return errors.New("smtp down")
		},
	}
	app1.check(target) // pending
	app1.check(target) // down with pending DOWN (failed notify)

	var notifyCalls int
	app2 := &App{
		cfg:       cfg,
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: stateFile,
		mailer: func(_ string, textBody, htmlBody string) error {
			notifyCalls++
			if !strings.Contains(textBody, "failed") || !strings.Contains(htmlBody, "Service unavailable") {
				return fmt.Errorf("unexpected retry alert payload")
			}
			return nil
		},
	}
	app2.loadState()
	app2.check(target) // continued failure should retry pending DOWN and ack

	if notifyCalls != 1 {
		t.Fatalf("expected one DOWN retry after restart, got %d", notifyCalls)
	}
	app2.mu.RLock()
	defer app2.mu.RUnlock()
	state := app2.states[target.Name]
	if state.StateAlertPending != "" {
		t.Fatalf("expected pending DOWN cleared after successful retry, got %q", state.StateAlertPending)
	}
}

func TestLoadStateReportsInvalidStateAndKeepsCurrentState(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantLog string
	}{
		{name: "malformed JSON", content: `{`, wantLog: "state decode failed"},
		{name: "null state", content: `{"Example":null}`, wantLog: `target "Example" has a null state`},
		{name: "mismatched target name", content: `{"Example":{"name":"Other"}}`, wantLog: `target key "Example" does not match state name "Other"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stateFile := filepath.Join(t.TempDir(), "state.json")
			if err := os.WriteFile(stateFile, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			original := &TargetState{Name: "Existing", Status: "up"}
			app := &App{stateFile: stateFile, states: map[string]*TargetState{"Existing": original}}

			var logs bytes.Buffer
			previousWriter := log.Writer()
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(previousWriter) })
			app.loadState()

			if !strings.Contains(logs.String(), tc.wantLog) {
				t.Fatalf("expected log to contain %q, got %q", tc.wantLog, logs.String())
			}
			if app.states["Existing"] != original || len(app.states) != 1 {
				t.Fatalf("invalid state replaced current state: %#v", app.states)
			}
		})
	}
}

func TestLoadStateIgnoresMissingFile(t *testing.T) {
	stateFile := filepath.Join(t.TempDir(), "missing-state.json")
	app := &App{stateFile: stateFile, states: map[string]*TargetState{}}

	var logs bytes.Buffer
	previousWriter := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previousWriter) })
	app.loadState()

	if logs.Len() != 0 {
		t.Fatalf("expected missing state file to be silent, got %q", logs.String())
	}
	if len(app.states) != 0 {
		t.Fatalf("expected empty state, got %#v", app.states)
	}
}

func TestReconcileTargetsUpdatesURLAndRetainsInactiveState(t *testing.T) {
	stateFile := filepath.Join(t.TempDir(), "state.json")
	state := &TargetState{Name: "Kept", URL: "https://old.example.com", Status: "down", ConsecutiveFail: 4, StateAlertPending: "DOWN", DownAlertSent: true}
	removed := &TargetState{Name: "Removed", URL: "https://removed.example.com", Status: "up"}
	app := &App{
		cfg:       Config{Targets: []Target{{Name: "Kept", URL: "https://new.example.com"}}},
		states:    map[string]*TargetState{"Kept": state, "Removed": removed},
		stateFile: stateFile,
	}

	app.reconcileTargets()
	if state.URL != "https://new.example.com" || state.ConsecutiveFail != 4 || state.StateAlertPending != "DOWN" || !state.DownAlertSent {
		t.Fatalf("URL reconciliation changed identity state unexpectedly: %+v", state)
	}
	if removed.InactiveSince.IsZero() {
		t.Fatal("expected removed target to be marked inactive")
	}

	var saved map[string]*TargetState
	b, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &saved); err != nil {
		t.Fatal(err)
	}
	if saved["Removed"].InactiveSince.IsZero() {
		t.Fatal("expected inactive marker to persist")
	}
}

func TestReconcileTargetsPurgesExpiredInactiveStateAndReactivatesConfiguredState(t *testing.T) {
	expired := &TargetState{Name: "Expired", InactiveSince: time.Now().Add(-removedTargetRetention - time.Second)}
	reactivated := &TargetState{Name: "Back", URL: "https://old.example.com", InactiveSince: time.Now().Add(-time.Hour), Status: "down", ConsecutiveFail: 2}
	app := &App{cfg: Config{Targets: []Target{{Name: "Back", URL: "https://current.example.com"}}}, states: map[string]*TargetState{"Expired": expired, "Back": reactivated}, stateFile: filepath.Join(t.TempDir(), "state.json")}

	app.reconcileTargets()
	if _, ok := app.states["Expired"]; ok {
		t.Fatal("expected expired inactive state to be removed")
	}
	if reactivated.URL != "https://current.example.com" || !reactivated.InactiveSince.IsZero() || reactivated.Status != "down" || reactivated.ConsecutiveFail != 2 {
		t.Fatalf("expected configured target state to reactivate with history preserved: %+v", reactivated)
	}
}

func TestHealthHandlerReturnsOK(t *testing.T) {
	app := &App{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	app.health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "text/plain" {
		t.Fatalf("expected text/plain content type, got %q", rec.Header().Get("Content-Type"))
	}
	if rec.Body.String() != "ok\n" {
		t.Fatalf("unexpected health body: %q", rec.Body.String())
	}
}

func TestStatusJSONReturnsSiteAndConfiguredTargetOrder(t *testing.T) {
	cfg := Config{
		SiteName: "Example Site",
		Targets: []Target{
			{Name: "A", URL: "https://a.example.com", ExpectedStatus: []int{200}},
			{Name: "B", URL: "https://b.example.com", ExpectedStatus: []int{200}},
		},
	}
	app := &App{
		cfg: cfg,
		states: map[string]*TargetState{
			"A": {Name: "A", URL: "https://a.example.com", Status: "up", Detail: "HTTP 200"},
		},
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	app.statusJSON(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected application/json content type, got %q", rec.Header().Get("Content-Type"))
	}
	var payload struct {
		SiteName string        `json:"site_name"`
		Targets  []TargetState `json:"targets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("status json unmarshal failed: %v", err)
	}
	if payload.SiteName != "Example Site" {
		t.Fatalf("unexpected site name %q", payload.SiteName)
	}
	if len(payload.Targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(payload.Targets))
	}
	if payload.Targets[0].Name != "A" || payload.Targets[1].Name != "B" {
		t.Fatalf("unexpected target order: %#v", payload.Targets)
	}
	if payload.Targets[1].Status != "unknown" {
		t.Fatalf("expected missing state to default to unknown, got %q", payload.Targets[1].Status)
	}
}

func TestDashboardHandlerRootAndNotFound(t *testing.T) {
	app := &App{
		cfg: Config{
			SiteName: "Example",
			Targets:  []Target{{Name: `<script>alert("x")</script>`, URL: "https://example.com", ExpectedStatus: []int{200}}},
		},
		states: map[string]*TargetState{},
	}

	notFoundRec := httptest.NewRecorder()
	notFoundReq := httptest.NewRequest(http.MethodGet, "/not-found", nil)
	app.dashboard(notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected HTTP 404 for non-root dashboard path, got %d", notFoundRec.Code)
	}

	rootRec := httptest.NewRecorder()
	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	app.dashboard(rootRec, rootReq)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 for root dashboard path, got %d", rootRec.Code)
	}
	body := rootRec.Body.String()
	if !strings.Contains(body, "&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;") {
		t.Fatal("expected dashboard output to escape target name")
	}
}

func TestCertificateWarningSendsOncePerCertificateDate(t *testing.T) {
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer tlsServer.Close()

	target := Target{Name: "TLS Example", URL: tlsServer.URL, ExpectedStatus: []int{http.StatusOK}}
	var notifyCalls int
	app := &App{
		cfg:       Config{SiteName: "Example", EmailDisplayName: "Example Monitor", FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 36500, Targets: []Target{target}},
		client:    tlsServer.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
		mailer: func(_ string, textBody, htmlBody string) error {
			notifyCalls++
			if !strings.Contains(textBody, "expires on") || !strings.Contains(htmlBody, "Certificate expires soon") {
				return fmt.Errorf("unexpected certificate alert content")
			}
			return nil
		},
	}

	app.check(target)
	app.check(target)
	if notifyCalls != 1 {
		t.Fatalf("expected one certificate warning for same cert date, got %d", notifyCalls)
	}

	app.mu.RLock()
	defer app.mu.RUnlock()
	state := app.states[target.Name]
	if state.CertWarnedFor == "" {
		t.Fatal("expected certificate warning ack key to be recorded")
	}
	if state.CertAlertPending != "" {
		t.Fatalf("expected no pending certificate alert after successful send, got %q", state.CertAlertPending)
	}
}

func TestCertificateWarningStatePersistsAcrossRestart(t *testing.T) {
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer tlsServer.Close()

	stateFile := filepath.Join(t.TempDir(), "state.json")
	target := Target{Name: "TLS Example", URL: tlsServer.URL, ExpectedStatus: []int{http.StatusOK}}
	cfg := Config{SiteName: "Example", EmailDisplayName: "Example Monitor", FailuresBeforeAlert: 2, SuccessesBeforeRecovery: 2, CertificateWarningDays: 36500, Targets: []Target{target}}

	app1 := &App{
		cfg:       cfg,
		client:    tlsServer.Client(),
		states:    map[string]*TargetState{},
		stateFile: stateFile,
		mailer: func(_ string, _ string, _ string) error {
			return nil
		},
	}
	app1.check(target)

	var notifyCalls int
	app2 := &App{
		cfg:       cfg,
		client:    tlsServer.Client(),
		states:    map[string]*TargetState{},
		stateFile: stateFile,
		mailer: func(_ string, _ string, _ string) error {
			notifyCalls++
			return nil
		},
	}
	app2.loadState()
	app2.check(target)
	if notifyCalls != 0 {
		t.Fatalf("expected no duplicate cert warning after restart for same cert date, got %d", notifyCalls)
	}
}

func TestConcurrentChecksPreserveConsistentState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	target := Target{Name: "Concurrent", URL: server.URL, ExpectedStatus: []int{http.StatusOK}}
	app := &App{
		cfg:       Config{FailuresBeforeAlert: 3, SuccessesBeforeRecovery: 2, CertificateWarningDays: 14, Targets: []Target{target}},
		client:    server.Client(),
		states:    map[string]*TargetState{},
		stateFile: filepath.Join(t.TempDir(), "state.json"),
	}

	const attempts = 20
	var wg sync.WaitGroup
	wg.Add(attempts)
	for i := 0; i < attempts; i++ {
		go func() {
			defer wg.Done()
			app.check(target)
		}()
	}
	wg.Wait()

	app.mu.RLock()
	defer app.mu.RUnlock()
	state := app.states[target.Name]
	if state == nil {
		t.Fatal("expected state after concurrent checks")
	}
	if state.Status != "up" {
		t.Fatalf("expected up status after concurrent successful checks, got %q", state.Status)
	}
	if state.ConsecutiveFail != 0 {
		t.Fatalf("expected zero consecutive failures, got %d", state.ConsecutiveFail)
	}
	if state.ConsecutiveOK != attempts {
		t.Fatalf("expected %d consecutive successes, got %d", attempts, state.ConsecutiveOK)
	}
}
