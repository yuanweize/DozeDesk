package screenoff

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
	if os.Getenv("SCREENOFF_LAUNCHD_TEST_HELPER") != "1" {
		t.Skip("only run as disposable launchd helper")
	}
	port, e := strconv.Atoi(os.Getenv("SCREENOFF_TEST_PORT"))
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
	a := &agent{dir: os.Getenv("SCREENOFF_TEST_DIR"), config: c, sleep: func() error { t.Fatal("unexpected display action"); return nil }}
	if os.Getenv("SCREENOFF_TEST_TIMER") == "1" {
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
	if os.Getenv("SCREENOFF_LAUNCHD_CI") != "1" {
		t.Skip("set SCREENOFF_LAUNCHD_CI=1 to register a disposable local job")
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
	label := "eu.hktse.screenoff.test." + fmt.Sprint(os.Getpid())
	target := domain + "/" + label
	c := testConfig()
	c.Port = port
	c.Endpoints = []Endpoint{{"lan", "127.0.0.1", "127.0.0.0/8"}}
	c.PairIP = "127.0.0.1"
	p := filepath.Join(dir, "test.plist")
	config := M{"Label": label, "ProgramArguments": []string{self, "-test.run=^TestLaunchdHelper$", "-test.v"}, "EnvironmentVariables": M{"SCREENOFF_LAUNCHD_TEST_HELPER": "1", "SCREENOFF_TEST_PORT": fmt.Sprint(port), "SCREENOFF_TEST_DIR": dir}, "Sockets": socketSpec(c), "RunAtLoad": false, "KeepAlive": false, "ThrottleInterval": 1, "StandardOutPath": filepath.Join(dir, "stdout.log"), "StandardErrorPath": filepath.Join(dir, "stderr.log")}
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
	if os.Getenv("SCREENOFF_LAUNCHD_CI") != "1" {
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
	label := "eu.hktse.screenoff.timer-test." + fmt.Sprint(os.Getpid())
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
	config := M{"Label": label, "ProgramArguments": []string{self, "-test.run=^TestLaunchdHelper$", "-test.v"}, "EnvironmentVariables": M{"SCREENOFF_LAUNCHD_TEST_HELPER": "1", "SCREENOFF_TEST_PORT": fmt.Sprint(port), "SCREENOFF_TEST_DIR": dir, "SCREENOFF_TEST_TIMER": "1"}, "Sockets": socketSpec(c), "RunAtLoad": false, "KeepAlive": M{"PathState": M{timerPath(dir): true}}, "ThrottleInterval": 1, "StandardOutPath": filepath.Join(dir, "stdout.log"), "StandardErrorPath": filepath.Join(dir, "stderr.log")}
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
