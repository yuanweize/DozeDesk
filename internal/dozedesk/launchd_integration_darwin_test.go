package dozedesk

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"howett.net/plist"
)

func TestLaunchdHelper(t *testing.T) {
	if os.Getenv("DOZEDESK_LAUNCHD_TEST_HELPER") != "1" {
		t.Skip("only run as disposable launchd helper")
	}
	port, e := strconv.Atoi(os.Getenv("DOZEDESK_TEST_PORT"))
	if e != nil {
		t.Fatal(e)
	}
	c := testConfig()
	c.Port = port
	c.Endpoints = []Endpoint{{"lan", "127.0.0.1", "127.0.0.0/8"}}
	c.PairIP = "127.0.0.1"
	listeners, e := activateListeners(c)
	if e != nil {
		t.Fatal(e)
	}
	a := &agent{dir: os.Getenv("DOZEDESK_TEST_DIR"), config: c, sleep: func() error { t.Fatal("unexpected display action"); return nil }}
	if os.Getenv("DOZEDESK_TEST_TIMER") == "1" {
		a.remote = &remoteOps{mute: func(bool) error { return nil }, mediaAvailable: func() bool { return false }}
		a.sleep = func() error {
			f, e := os.OpenFile(filepath.Join(a.dir, "fired"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			defer f.Close()
			_, e = f.WriteString("fired\n")
			return e
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if e = serveInherited(ctx, a, listeners, 1500*time.Millisecond); e != nil {
		t.Fatal(e)
	}
}
func TestNativeLaunchdIntegration(t *testing.T) {
	if os.Getenv("DOZEDESK_LAUNCHD_CI") != "1" {
		t.Skip("set DOZEDESK_LAUNCHD_CI=1 to register a disposable local job")
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	if exec.Command("/bin/launchctl", "print", domain).Run() != nil {
		t.Skip("GUI launchd domain unavailable")
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	self, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	label := "eu.hktse.dozedesk.test." + fmt.Sprint(os.Getpid())
	target := domain + "/" + label
	c := testConfig()
	c.Port = port
	c.Endpoints = []Endpoint{{"lan", "127.0.0.1", "127.0.0.0/8"}}
	c.PairIP = "127.0.0.1"
	p := filepath.Join(dir, "test.plist")
	config := M{"Label": label, "ProgramArguments": []string{self, "-test.run=^TestLaunchdHelper$", "-test.v"}, "EnvironmentVariables": M{"DOZEDESK_LAUNCHD_TEST_HELPER": "1", "DOZEDESK_TEST_PORT": fmt.Sprint(port), "DOZEDESK_TEST_DIR": dir}, "Sockets": socketSpec(c), "RunAtLoad": false, "KeepAlive": false, "ThrottleInterval": 1, "StandardOutPath": filepath.Join(dir, "stdout.log"), "StandardErrorPath": filepath.Join(dir, "stderr.log")}
	b, e := plist.Marshal(config, plist.XMLFormat)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	if out, e := exec.Command("/bin/launchctl", "bootstrap", domain, p).CombinedOutput(); e != nil {
		t.Fatalf("bootstrap: %v %s", e, out)
	}
	defer func() { _ = exec.Command("/bin/launchctl", "bootout", target).Run() }()
	status := func() string {
		out, e := exec.Command("/bin/launchctl", "print", target).CombinedOutput()
		if e != nil {
			t.Fatalf("launchctl: %v %s", e, out)
		}
		return string(out)
	}
	if !strings.Contains(status(), "state = not running") {
		t.Fatal("job must begin idle")
	}
	client := http.Client{Timeout: 5 * time.Second}
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest("GET", c.Endpoints[0].URL(port)+"/status", nil)
		req.Header.Set("Authorization", "Bearer "+c.Token)
		r, e := client.Do(req)
		if e != nil {
			out, _ := os.ReadFile(filepath.Join(dir, "stdout.log"))
			t.Fatalf("activation %d: %v; worker log %s", i, e, out)
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			t.Fatalf("status %d", r.StatusCode)
		}
		deadline := time.Now().Add(8 * time.Second)
		for {
			if strings.Contains(status(), "state = not running") {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("worker did not exit")
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	s := status()
	if !strings.Contains(s, "runs = 2") {
		t.Fatalf("expected two real activations: %s", s)
	}
}

func TestNativeTimerRestart(t *testing.T) {
	if os.Getenv("DOZEDESK_LAUNCHD_CI") != "1" {
		t.Skip("opt-in disposable launchd timer job")
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	if exec.Command("/bin/launchctl", "print", domain).Run() != nil {
		t.Skip("GUI launchd domain unavailable")
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	self, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	label := "eu.hktse.dozedesk.timer-test." + fmt.Sprint(os.Getpid())
	target := domain + "/" + label
	c := testConfig()
	c.Port = port
	c.Endpoints = []Endpoint{{"lan", "127.0.0.1", "127.0.0.0/8"}}
	c.PairIP = "127.0.0.1"
	id := strings.Repeat("a", 64)
	if e = writeJSON(devicePath(dir, id), deviceRecord{ID: id, Name: "test", Expires: time.Now().Add(time.Hour).Unix()}); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "test.plist")
	config := M{"Label": label, "ProgramArguments": []string{self, "-test.run=^TestLaunchdHelper$", "-test.v"}, "EnvironmentVariables": M{"DOZEDESK_LAUNCHD_TEST_HELPER": "1", "DOZEDESK_TEST_PORT": fmt.Sprint(port), "DOZEDESK_TEST_DIR": dir, "DOZEDESK_TEST_TIMER": "1"}, "Sockets": socketSpec(c), "RunAtLoad": false, "KeepAlive": M{"PathState": M{timerPath(dir): true}}, "ThrottleInterval": 1, "StandardOutPath": filepath.Join(dir, "stdout.log"), "StandardErrorPath": filepath.Join(dir, "stderr.log")}
	b, e := plist.Marshal(config, plist.XMLFormat)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	if out, e := exec.Command("/bin/launchctl", "bootstrap", domain, p).CombinedOutput(); e != nil {
		t.Fatalf("bootstrap: %v %s", e, out)
	}
	defer exec.Command("/bin/launchctl", "bootout", target).Run()
	status := func() string {
		out, e := exec.Command("/bin/launchctl", "print", target).CombinedOutput()
		if e != nil {
			t.Fatalf("launchctl: %v %s", e, out)
		}
		return string(out)
	}
	if !strings.Contains(status(), "state = not running") {
		t.Fatal("timer-free job must begin idle")
	}
	if e = writeJSON(timerPath(dir), remoteTimer{Owner: id, Due: time.Now().Add(8 * time.Second).Unix()}); e != nil {
		t.Fatal(e)
	}
	// Wake via socket as the production HTTP request would. PathState then keeps
	// the job eligible for restart while the persisted timer exists.
	client := http.Client{Timeout: 5 * time.Second}
	req, _ := http.NewRequest("GET", c.Endpoints[0].URL(port)+"/status", nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)
	r, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatal(r.StatusCode)
	}
	if out, e := exec.Command("/bin/launchctl", "kill", "SIGKILL", target).CombinedOutput(); e != nil {
		t.Fatalf("kill disposable worker: %v %s", e, out)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		data, _ := os.ReadFile(filepath.Join(dir, "fired"))
		if string(data) == "fired\n" && strings.Contains(status(), "state = not running") {
			break
		}
		if time.Now().After(deadline) {
			out, _ := os.ReadFile(filepath.Join(dir, "stdout.log"))
			t.Fatalf("timer failed after worker restart: %s %s", status(), out)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if _, e = os.Stat(timerPath(dir)); !os.IsNotExist(e) {
		t.Fatal("pending timer not consumed")
	}
	t.Log("PASS: persisted timer survived killed worker, executed once through mock native actions, then returned to zero workers")
}

func TestLoginWorkerHelper(t *testing.T) {
	dir := os.Getenv("DOZEDESK_LOGIN_TEST_DIR")
	if dir == "" {
		t.Skip("only run as disposable login worker")
	}
	// Test the production serve loop without opening a LAN listener in CI.
	// The production CLI still validates configuration and rejects loopback.
	var c Config
	if err := readJSON(filepath.Join(dir, "config.json"), &c); err != nil {
		t.Fatal(err)
	}
	if err := serve(dir, c); err != nil {
		t.Fatal(err)
	}
}

func TestNativeLoginAutostart(t *testing.T) {
	if os.Getenv("DOZEDESK_LAUNCHD_CI") != "1" {
		t.Skip("set DOZEDESK_LAUNCHD_CI=1 to register a disposable local job")
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	if exec.Command("/bin/launchctl", "print", domain).Run() != nil {
		t.Skip("GUI launchd domain unavailable")
	}
	held, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	dir := t.TempDir()
	c := testConfig()
	c.Port = held.Addr().(*net.TCPAddr).Port
	c.PairIP = "127.0.0.1"
	c.Endpoints = []Endpoint{{"lan", "127.0.0.1", "127.0.0.0/8"}}
	if err := writeJSON(filepath.Join(dir, "config.json"), c); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	label := fmt.Sprintf("eu.hktse.dozedesk.login-test.%d", os.Getpid())
	target := domain + "/" + label
	p := filepath.Join(dir, "login.plist")
	spec := loginAgentSpec(label, self, dir)
	if _, ok := spec["Sockets"]; ok {
		t.Fatal("login worker must own the listeners")
	}
	spec["ProgramArguments"] = []string{self, "-test.run=^TestLoginWorkerHelper$", "-test.v"}
	spec["EnvironmentVariables"] = M{"DOZEDESK_LOGIN_TEST_DIR": dir}
	spec["StandardOutPath"] = filepath.Join(dir, "test.log")
	b, err := plist.Marshal(spec, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/bin/launchctl", "bootstrap", domain, p).CombinedOutput(); err != nil {
		t.Fatalf("bootstrap: %v %s", err, out)
	}
	defer func() { _ = exec.Command("/bin/launchctl", "bootout", target).Run() }()
	waitFor := func(reason string, predicate func() bool) {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		for !predicate() {
			if time.Now().After(deadline) {
				runtime, _ := os.ReadFile(filepath.Join(dir, "runtime.log"))
				out, _ := os.ReadFile(filepath.Join(dir, "test.log"))
				t.Fatalf("%s: runtime=%s helper=%s", reason, runtime, out)
			}
			time.Sleep(150 * time.Millisecond)
		}
	}
	logContains := func(s string) bool {
		b, _ := os.ReadFile(filepath.Join(dir, "runtime.log"))
		return strings.Contains(string(b), s)
	}
	// No request or kickstart: RunAtLoad must bring up the worker itself.
	waitFor("agent did not attempt bind at load", func() bool { return logContains("Waiting for lan address") })
	_ = held.Close()
	waitFor("agent did not recover its listener", func() bool { return localCheckVersion(c, version) == nil })
	if out, err := exec.Command("/bin/launchctl", "kill", "SIGKILL", target).CombinedOutput(); err != nil {
		t.Fatalf("kill disposable worker: %v %s", err, out)
	}
	waitFor("agent did not restart", func() bool {
		b, _ := os.ReadFile(filepath.Join(dir, "runtime.log"))
		return strings.Count(string(b), "Listening on ") >= 2 && localCheckVersion(c, version) == nil
	})
	t.Log("PASS: login bootstrap without HTTP, exact listener retried after unavailable bind, killed worker restarted")
}
