package dozedesk

import (
	"context"
	"crypto/rand"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"howett.net/plist"
)

//go:embed assets
var assets embed.FS

type M = map[string]any

func uuid() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]))
}
func action(id string, p M) M {
	return M{"WFWorkflowActionIdentifier": id, "WFWorkflowActionParameters": p}
}
func native(id string, p M) M { return action("is.workflow.actions."+id, p) }
func intent(id, u string) M {
	return action("io.tailscale.ipn.ios."+id, M{"AppIntentDescriptor": M{"AppIntentIdentifier": id, "BundleIdentifier": "io.tailscale.ipn.ios", "TeamIdentifier": "W5364U7YZB", "Name": "Tailscale"}, "ShowWhenRun": false, "UUID": u})
}
func textToken(s string, attachments M) M {
	return M{"WFSerializationType": "WFTextTokenString", "Value": M{"string": s, "attachmentsByRange": attachments}}
}
func literal(s string) M { return textToken(s, M{}) }
func ref(u, n string) M  { return M{"Type": "ActionOutput", "OutputUUID": u, "OutputName": n} }
func dict(k string, v M) M {
	items := []M{}
	if k != "" {
		items = append(items, M{"WFItemType": 0, "WFKey": literal(k), "WFValue": v})
	}
	return M{"WFSerializationType": "WFDictionaryFieldValue", "Value": M{"WFDictionaryFieldValueItems": items}}
}
func workflow(mode, url, token string, generic bool) M {
	actions := []M{}
	questions := []M{}
	u, v := literal(url), literal("Bearer "+token)
	if generic {
		x, y := uuid(), uuid()
		actions = append(actions, native("gettext", M{"WFTextActionText": "", "UUID": x}), native("gettext", M{"WFTextActionText": "", "UUID": y}))
		questions = append(questions, M{"ActionIndex": 0, "Category": "Parameter", "ParameterKey": "WFTextActionText", "Text": "Paste the complete API URL from your DozeDesk pairing page", "DefaultValue": ""}, M{"ActionIndex": 1, "Category": "Parameter", "ParameterKey": "WFTextActionText", "Text": "Paste the complete Authorization value (including Bearer)", "DefaultValue": ""})
		u = textToken("￼", M{"{0, 1}": ref(x, "Text")})
		v = textToken("￼", M{"{0, 1}": ref(y, "Text")})
	}
	post := func() M {
		return native("downloadurl", M{"WFURL": u, "WFHTTPMethod": "POST", "WFHTTPBodyType": "JSON", "WFJSONValues": dict("", nil), "ShowHeaders": true, "WFHTTPHeaders": dict("Authorization", v), "UUID": uuid()})
	}
	if mode == "tailscale" {
		s, g := uuid(), uuid()
		statusRef := ref(s, "Status")
		statusRef["Aggrandizements"] = []M{{"Type": "WFPropertyVariableAggrandizement", "PropertyName": "connected"}}
		subject := M{"Type": "Variable", "Variable": M{"WFSerializationType": "WFTextTokenAttachment", "Value": statusRef}}
		actions = append(actions, intent("GetStatusIntent", s), native("conditional", M{"GroupingIdentifier": g, "WFControlFlowMode": 0, "WFInput": subject, "WFCondition": 4, "WFBooleanValue": true}), post(), native("conditional", M{"GroupingIdentifier": g, "WFControlFlowMode": 1}), intent("ConnectIntent", uuid()), native("delay", M{"WFDelayTime": 5}), post(), intent("DisconnectIntent", uuid()), native("conditional", M{"GroupingIdentifier": g, "WFControlFlowMode": 2, "UUID": uuid()}))
	} else {
		actions = append(actions, post())
	}
	actions = append(actions, native("nothing", M{}))
	name := "Screen Off"
	if mode == "tailscale" {
		name += " (Tailscale)"
	}
	return M{"WFWorkflowActions": actions, "WFWorkflowClientVersion": "2700.0.4", "WFWorkflowClientRelease": "27.0", "WFWorkflowMinimumClientVersion": 900, "WFWorkflowMinimumClientVersionString": "900", "WFWorkflowIcon": M{"WFWorkflowIconGlyphNumber": 59511, "WFWorkflowIconStartColor": 2846468607}, "WFWorkflowName": name, "WFWorkflowImportQuestions": questions, "WFWorkflowTypes": []string{}, "WFWorkflowInputContentItemClasses": []string{}, "WFWorkflowOutputContentItemClasses": []string{}, "WFWorkflowHasOutputFallback": false}
}
func signShortcut(w M, dest string) error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("Apple signing is available only on macOS")
	}
	b, e := plist.Marshal(w, plist.BinaryFormat)
	if e != nil {
		return e
	}
	tmp, e := os.MkdirTemp("", "dozedesk-sign-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	in := filepath.Join(tmp, "input.shortcut")
	out := filepath.Join(tmp, "output.shortcut")
	if e = os.WriteFile(in, b, 0600); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/shortcuts", "sign", "--mode", "anyone", "--input", in, "--output", out)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Apple shortcut signing failed: %w", err)
	}
	signed, e := os.ReadFile(out)
	if e != nil {
		return e
	}
	if len(signed) < 1000 {
		return fmt.Errorf("invalid signed output")
	}
	return writeAtomic(dest, signed, 0600)
}

// A URL-only launcher never embeds a full-control credential. Safari retains
// its own scoped HttpOnly device cookie after a one-time browser pairing.
func openWorkflow(url string, generic bool) M {
	u := uuid()
	w := workflow("lan", "", "", false)
	w["WFWorkflowName"] = "DozeDesk"
	w["WFWorkflowActions"] = []M{
		native("url", M{"WFURLActionURL": literal(url), "UUID": u}),
		native("openurl", M{"WFInput": M{"WFSerializationType": "WFTextTokenAttachment", "Value": ref(u, "URL")}}),
	}
	if generic {
		w["WFWorkflowImportQuestions"] = []M{{"ActionIndex": 0, "Category": "Parameter", "ParameterKey": "WFURLActionURL", "Text": "Paste the DozeDesk control panel URL", "DefaultValue": ""}}
	}
	return w
}
func buildTemplates() error {
	for _, mode := range []string{"lan", "tailscale"} {
		p := filepath.Join("internal", "dozedesk", "assets", "templates", mode+".shortcut")
		if e := signShortcut(workflow(mode, "", "", true), p); e != nil {
			return e
		}
		fmt.Println("Signed credential-free template:", p)
	}
	return signShortcut(openWorkflow("", true), filepath.Join("internal", "dozedesk", "assets", "templates", "remote.shortcut"))
}

type PairState struct {
	RemoteURL    string          `json:"remote_url,omitempty"`
	Code         string          `json:"code"`
	Expires      int64           `json:"expires"`
	Personalized map[string]bool `json:"personalized"`
}

func createPair(dir string, c Config, personal bool) error {
	code, e := randomHex(24)
	if e != nil {
		return e
	}
	p := PairState{Code: code, Expires: time.Now().Add(15 * time.Minute).Unix(), Personalized: map[string]bool{}}
	if personal && runtime.GOOS != "darwin" {
		fmt.Println(cliText("Windows uses signed templates with two import fields; no Apple signing CLI."))
		personal = false
	}
	if personal {
		fmt.Println(cliText("Signing private, preconfigured shortcut(s) with Apple…"))
	}
	pairDir := filepath.Join(dir, "pair")
	if e = os.MkdirAll(pairDir, 0700); e != nil {
		return e
	}
	for _, ep := range c.Endpoints {
		if ep.Mode == "pair-only" {
			continue
		}
		p.Personalized[ep.Mode] = false
		if personal {
			path := filepath.Join(pairDir, code+"-"+ep.Mode+".shortcut")
			if e = signShortcut(workflow(ep.Mode, ep.URL(c.Port)+"/sleep", c.Token, false), path); e != nil {
				fmt.Fprintln(os.Stderr, cliText("Warning:"), e, "; using generic template")
			} else {
				p.Personalized[ep.Mode] = true
			}
		}
		if !p.Personalized[ep.Mode] {
			if _, e = assets.ReadFile("assets/templates/" + ep.Mode + ".shortcut"); e != nil {
				return fmt.Errorf("signed generic template missing: %w", e)
			}
		}
	}
	p.RemoteURL, e = remotePair(dir, c, false, personal)
	if e != nil {
		return e
	}
	p.Expires = time.Now().Add(15 * time.Minute).Unix()
	if e = writeJSON(filepath.Join(dir, "pair.json"), p); e != nil {
		return e
	}
	// Only the active pairing files are retained.
	if files, e := os.ReadDir(pairDir); e == nil {
		for _, f := range files {
			if !f.IsDir() && !strings.HasPrefix(f.Name(), code+"-") && strings.HasSuffix(f.Name(), ".shortcut") {
				_ = os.Remove(filepath.Join(pairDir, f.Name()))
			}
		}
	}
	url := "http://" + c.PairIP + fmt.Sprintf(":%d/p/%s", c.Port, code)
	fmt.Println("\n  DozeDesk · " + cliText("Pair your phone") + "\n  " + cliText("Open on the same trusted Wi-Fi (or selected tailnet)."))
	for _, ep := range c.Endpoints {
		if ep.Mode != "pair-only" {
			fmt.Printf("  %-10s %s/sleep\n", ep.Mode, ep.URL(c.Port))
		}
	}
	fmt.Println("  " + cliText("API key (private — do not share):") + " " + c.Token)
	fmt.Println("  " + cliText("Pairing link (15 min):") + " " + url)
	printQR(url)
	for _, ep := range c.Endpoints {
		if ep.Mode == "tailscale" && ep.IP != c.PairIP {
			fmt.Println("  "+cliText("Alternate tailnet pairing:"), ep.URL(c.Port)+"/p/"+code)
		}
	}
	fmt.Println("  " + cliText("Scan QR to open the remote or install the legacy Screen Off shortcut."))
	return nil
}
