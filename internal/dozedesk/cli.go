package dozedesk

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

const version = "0.4.4"
const defaultPort = 18745
const label = "eu.hktse.dozedesk"

type Endpoint struct {
	Mode string `json:"mode"`
	IP   string `json:"ip"`
	CIDR string `json:"cidr"`
}
type Config struct {
	Version   int        `json:"version"`
	Token     string     `json:"token"`
	Port      int        `json:"port"`
	Endpoints []Endpoint `json:"endpoints"`
	PairIP    string     `json:"pair_ip"`
}

func (e Endpoint) URL(port int) string { return "http://" + net.JoinHostPort(e.IP, fmt.Sprint(port)) }
func stateDir() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(p, "DozeDesk"), nil
}
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(mode); e == nil {
		_, e = f.Write(data)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func writeJSON(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return writeAtomic(path, b, 0600)
}
func readJSON(path string, v any) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func loadConfig(dir string) (Config, error) {
	var c Config
	e := readJSON(filepath.Join(dir, "config.json"), &c)
	if e != nil {
		return c, e
	}
	return c, c.Validate()
}
func (c Config) Validate() error {
	if c.Version != 1 || c.Port < 1024 || c.Port > 65535 || len(c.Token) != 64 || len(c.Endpoints) == 0 {
		return errors.New("invalid configuration")
	}
	if _, e := hex.DecodeString(c.Token); e != nil {
		return errors.New("invalid token")
	}
	seen := map[string]bool{}
	for _, v := range c.Endpoints {
		ip := net.ParseIP(v.IP)
		_, n, e := net.ParseCIDR(v.CIDR)
		if ip == nil || ip.To4() == nil || e != nil || !n.Contains(ip) || seen[v.IP] {
			return errors.New("invalid or duplicate endpoint")
		}
		seen[v.IP] = true
		switch v.Mode {
		case "lan", "pair-only":
			if !ip.IsPrivate() || ip.IsLoopback() {
				return errors.New("LAN address must be private")
			}
		case "tailscale":
			if !isTail(ip) {
				return errors.New("invalid Tailscale address")
			}
		default:
			return errors.New("invalid mode")
		}
	}
	if !seen[c.PairIP] {
		return errors.New("invalid pairing address")
	}
	api := 0
	for _, v := range c.Endpoints {
		if v.Mode != "pair-only" {
			api++
		}
	}
	if api == 0 {
		return errors.New("no API endpoint")
	}
	return nil
}
func isTail(ip net.IP) bool { _, n, _ := net.ParseCIDR("100.64.0.0/10"); return n.Contains(ip) }
func virtualAdapter(name string) bool {
	name = strings.ToLower(name)
	for _, prefix := range []string{"bridge", "vmnet", "vmenet", "vethernet", "virtualbox", "vmware", "docker", "vbox", "utun", "awdl", "llw", "tailscale", "wsl", "hyper-v"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
func candidates() []Endpoint {
	out := []Endpoint{}
	virtual := []Endpoint{}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			ip, n, e := net.ParseCIDR(a.String())
			if e != nil || ip.To4() == nil || !ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			candidate := Endpoint{"lan", ip.String(), n.String()}
			if virtualAdapter(i.Name) {
				virtual = append(virtual, candidate)
			} else {
				out = append(out, candidate)
			}
		}
	}
	out = append(out, virtual...)
	// UDP connect chooses the OS default route without sending a datagram.
	if c, e := net.Dial("udp4", "192.0.2.1:9"); e == nil {
		ip := c.LocalAddr().(*net.UDPAddr).IP.String()
		c.Close()
		for i := range out {
			if out[i].IP == ip {
				out[0], out[i] = out[i], out[0]
				break
			}
		}
	}
	return out
}
func tailscaleEndpoint() (Endpoint, error) {
	paths := []string{"tailscale"}
	switch runtime.GOOS {
	case "darwin":
		paths = append(paths, "/Applications/Tailscale.app/Contents/MacOS/Tailscale", "/opt/homebrew/bin/tailscale", "/usr/local/bin/tailscale")
	case "windows":
		paths = append(paths, filepath.Join(os.Getenv("ProgramFiles"), "Tailscale", "tailscale.exe"))
	}
	for _, p := range paths {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		b, e := exec.CommandContext(ctx, p, "ip", "-4").Output()
		cancel()
		if e != nil {
			continue
		}
		ip := net.ParseIP(strings.TrimSpace(string(b)))
		if ip == nil || !isTail(ip) {
			continue
		}
		return Endpoint{"tailscale", ip.String(), "100.64.0.0/10"}, nil
	}
	return Endpoint{}, errors.New("Tailscale not connected; connect the computer first")
}
func chooseEndpoints(mode, lanIP string) ([]Endpoint, string, error) {
	list := candidates()
	var lan *Endpoint
	for _, v := range list {
		if lanIP == "" || lanIP == v.IP {
			x := v
			lan = &x
			break
		}
	}
	if lanIP != "" && lan == nil {
		return nil, "", errors.New("requested LAN IP is not assigned to a private interface")
	}
	out := []Endpoint{}
	pair := ""
	switch mode {
	case "lan", "both":
		if lan == nil {
			return nil, "", errors.New("no private IPv4 LAN address; use --lan-ip or Tailscale")
		}
		out = append(out, *lan)
		pair = lan.IP
	case "tailscale":
		if lan != nil {
			x := *lan
			x.Mode = "pair-only"
			out = append(out, x)
			pair = x.IP
		}
	default:
		return nil, "", errors.New("mode must be lan, tailscale or both")
	}
	if mode == "tailscale" || mode == "both" {
		t, e := tailscaleEndpoint()
		if e != nil {
			return nil, "", e
		}
		out = append(out, t)
		if pair == "" {
			pair = t.IP
		}
	}
	return out, pair, nil
}
func localCheck(c Config) error { return localCheckVersion(c, "") }
func localCheckVersion(c Config, want string) error {
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}
	for _, ep := range c.Endpoints {
		if ep.Mode == "pair-only" {
			continue
		}
		req, _ := http.NewRequest("GET", ep.URL(c.Port)+"/status", nil)
		req.Header.Set("Authorization", "Bearer "+c.Token)
		r, e := client.Do(req)
		if e != nil {
			return e
		}
		var status struct {
			Version string `json:"version"`
		}
		if want != "" {
			e = json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&status)
		} else {
			_, e = io.Copy(io.Discard, r.Body)
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			return fmt.Errorf("%s returned %d", ep.IP, r.StatusCode)
		}
		if e != nil {
			return e
		}
		if want != "" && status.Version != want {
			return fmt.Errorf("worker version %q, want %q", status.Version, want)
		}

	}
	return nil
}
func ask(r *bufio.Reader, prompt, fallback string) string {
	fmt.Print(prompt)
	s, _ := r.ReadString('\n')
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	return s
}
func install(args []string, dir string) error {
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		return errors.New("install supports macOS and Windows only")
	}
	f := cliFlagSet("install")
	mode := f.String("mode", "", cliText("Choose transport")+" (lan, tailscale, both)")
	ip := f.String("lan-ip", "", cliText("Override detected LAN IP"))
	port := f.Int("port", defaultPort, cliText("Port"))
	personal := f.Bool("personalized", false, cliText("macOS: sign the preconfigured shortcut (Apple receives a copy)"))
	generic := f.Bool("generic", false, cliText("Skip personalized signing"))
	noPair := f.Bool("no-pair", false, cliText("Do not create a pairing link"))
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 {
		return errors.New("Unexpected positional argument")
	}
	cfgPath := filepath.Join(dir, "config.json")
	old, readErr := os.ReadFile(cfgPath)
	if readErr != nil && !os.IsNotExist(readErr) {
		return readErr
	}
	var portExplicit bool
	f.Visit(func(flag *flag.Flag) {
		if flag.Name == "port" {
			portExplicit = true
		}
	})
	reuse := readErr == nil && *mode == "" && *ip == "" && !portExplicit
	var c Config
	var e error
	if reuse {
		c, e = loadConfig(dir)
		if e != nil {
			return e
		}
		if !*personal && !*generic {
			*noPair = true
		}
		fmt.Println(cliText("Existing configuration detected; preserving transport, address, port and key."))
	} else {
		r := bufio.NewReader(os.Stdin)
		if *mode == "" {
			fmt.Println("DozeDesk " + version + " · " + cliText("Choose transport"))
			fmt.Printf("  1  %s\n  2  Tailscale\n  3  %s\n", cliText("Local Wi-Fi / Ethernet (recommended)"), cliText("Both"))
			switch ask(r, cliText("Select [1]:")+" ", "1") {
			case "1", "lan":
				*mode = "lan"
			case "2", "tailscale":
				*mode = "tailscale"
			case "3", "both":
				*mode = "both"
			default:
				return errors.New("invalid selection")
			}
			if runtime.GOOS == "darwin" && !*personal && !*generic && !*noPair {
				*personal = strings.EqualFold(ask(r, cliText("Preconfigure address + dedicated key? Apple receives a copy for signing. [y/N]:")+" ", "n"), "y")
			}
		}
		if *personal && *generic {
			return errors.New("choose only one signing option")
		}
		if *port < 1024 || *port > 65535 {
			return errors.New("port must be 1024–65535")
		}
		eps, pair, e := chooseEndpoints(*mode, *ip)
		if e != nil {
			return e
		}
		c = Config{Version: 1, Port: *port, Endpoints: eps, PairIP: pair}
		if readErr == nil {
			previous, e := loadConfig(dir)
			if e != nil {
				return e
			}
			c.Token = previous.Token
		} else if !os.IsNotExist(readErr) {
			return readErr
		} else {
			c.Token, e = randomHex(32)
			if e != nil {
				return e
			}
		}
	}
	if *personal && *generic {
		return errors.New("choose only one signing option")
	}
	if e = c.Validate(); e != nil {
		return e
	}
	if !reuse {
		if e = writeJSON(cfgPath, c); e != nil {
			return e
		}
	}
	restoreConfig := func() error {
		if readErr == nil {
			return writeAtomic(cfgPath, old, 0600)
		}
		if err := os.Remove(cfgPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if e = installAutostart(dir, restoreConfig); e != nil {
		if rollbackErr := restoreConfig(); rollbackErr != nil {
			return errors.Join(fmt.Errorf("autostart setup: %w", e), fmt.Errorf("restore config: %w", rollbackErr))
		}
		return fmt.Errorf("autostart setup: %w", e)
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		e = localCheck(c)
		if e == nil {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("service configured but health check failed: %w (run dozedesk doctor)", e)
		}
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println("✓ " + cliText("Installed and responding. No system sleep settings changed."))
	if *noPair {
		return nil
	}
	return createPair(dir, c, *personal)
}
func doctor(dir string) error {
	fmt.Println("DozeDesk "+version, "·", runtime.GOOS, runtime.GOARCH)
	fmt.Println(cliText("Detected private LAN addresses:"))
	for _, e := range candidates() {
		fmt.Println(" ", e.IP, e.CIDR)
	}
	if t, e := tailscaleEndpoint(); e == nil {
		fmt.Println("Tailscale:", t.IP)
	}
	c, e := loadConfig(dir)
	if e != nil {
		return e
	}
	for _, x := range c.Endpoints {
		fmt.Println(cliText("Configured:"), x.Mode, x.URL(c.Port))
	}
	if e = localCheck(c); e != nil {
		return e
	}
	fmt.Println("✓ " + cliText("Authenticated health check passed (no display action)"))
	return nil
}
func run() error {
	dir, e := stateDir()
	if e != nil {
		return e
	}
	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "--help" || os.Args[1] == "-h" {
		printCLIHelp()
		return nil
	}

	if len(os.Args) >= 3 && (os.Args[2] == "--help" || os.Args[2] == "-h") && os.Args[1] != "install" && os.Args[1] != "pair" && os.Args[1] != "uninstall" {
		printCLIHelp()
		return nil
	}

	switch os.Args[1] {
	case "install":
		if len(os.Args) == 3 && (os.Args[2] == "--help" || os.Args[2] == "-h") {
			return install(os.Args[2:], dir)
		}
		return installMigrated(os.Args[2:], dir)
	case "serve-activated":
		c, e := loadConfig(dir)
		if e != nil {
			return e
		}
		return serveActivated(dir, c)
	case "serve":
		c, e := loadConfig(dir)
		if e != nil {
			return e
		}
		return serve(dir, c)
	case "pair":
		f := cliFlagSet("pair")
		p := f.Bool("personalized", false, cliText("macOS: sign the preconfigured shortcut (Apple receives a copy)"))
		if e = f.Parse(os.Args[2:]); e != nil {
			return e
		}
		if f.NArg() != 0 {
			return errors.New("Unexpected positional argument")
		}
		c, e := loadConfig(dir)
		if e != nil {
			return e
		}
		if e = localCheck(c); e != nil {
			return e
		}
		return createPair(dir, c, *p)
	case "media":
		return mediaSocketCommand(dir, os.Args[2:])
	case "remote":
		c, e := loadConfig(dir)
		if e != nil {
			return e
		}
		return remoteCommand(dir, c, os.Args[2:])
	case "status", "doctor":
		if len(os.Args) != 2 {
			return errors.New("Unexpected positional argument")
		}
		return doctor(dir)
	case "uninstall":
		f := cliFlagSet("uninstall")
		purge := f.Bool("purge", false, cliText("Also delete configuration and keys"))
		if e = f.Parse(os.Args[2:]); e != nil {
			return e
		}
		if f.NArg() != 0 {
			return errors.New("Unexpected positional argument")
		}
		if e = uninstallAutostart(dir); e != nil {
			return e
		}
		if e = os.Remove(timerPath(dir)); e != nil && !os.IsNotExist(e) {
			return e
		}
		if e = restoreOwnedBrightness(); e != nil {
			return fmt.Errorf("service stopped; could not remove private dimming metadata: %w", e)
		}
		if *purge {
			// Keep the CLI executable so this works even when Windows is running it.
			for _, name := range []string{"config.json", "pair.json", "pair", "runtime.log", "agent.log", "remote-devices", "remote-invites", "launchers-v2", "icloud-share.json", "gamma-state", "timer.pending", "timer-result.json", displayAuditName, displayAuditName + ".previous"} {
				if e := os.RemoveAll(filepath.Join(dir, name)); e != nil {
					return e
				}
			}
			fmt.Println(cliText("Autostart, settings, pairing files and API key removed; CLI retained."))
			return nil
		}
		fmt.Println(cliText("Autostart removed; configuration retained."))
		return nil
	case "build-templates":
		return buildTemplates()
	case "version", "--version":
		fmt.Println(version)
		return nil
	default:
		return errors.New("unknown command; run dozedesk with no arguments")
	}
}
func printQR(url string) {
	q, e := qrcode.New(url, qrcode.Medium)
	if e == nil {
		fmt.Print(q.ToSmallString(false))
	}
}
func Main() {
	if e := initCLILanguage(); e != nil {
		fmt.Fprintln(os.Stderr, "DozeDesk:", e)
		os.Exit(1)
	}
	if e := run(); e != nil && !errors.Is(e, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "DozeDesk:", cliText("Error:"), cliText(e.Error()))
		os.Exit(1)
	}
}
