package dozedesk

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

var cliMessages map[string]string

// Only the interactive command invocation loads a dictionary. The worker
// never calls this code and retains no localization map.
func matchLocale(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.ReplaceAll(raw, "_", "-")
	raw = strings.SplitN(strings.SplitN(raw, ".", 2)[0], "@", 2)[0]
	if raw == "c" || raw == "posix" {
		return "en"
	}
	if raw == "zh" || strings.HasPrefix(raw, "zh-") {
		for _, part := range strings.Split(raw, "-") {
			switch part {
			case "hant", "tw", "hk", "mo":
				return "zh-Hant"
			case "hans":
				return "zh-Hans"
			}
		}
		return "zh-Hans"
	}
	switch base := strings.SplitN(raw, "-", 2)[0]; base {
	case "en", "cs", "de", "es", "fr", "pt", "it", "ru", "ja", "ko", "ar", "hi", "pl", "tr":
		return base
	}
	return ""
}
func cliLanguage(args []string, env func(string) string, system func() string) (string, []string, error) {
	explicit := ""
	explicitSet := false
	if len(args) > 0 && args[0] == "--lang" {
		if len(args) < 2 {
			return "", nil, fmt.Errorf("--lang requires a language code")
		}
		explicitSet = true
		explicit = args[1]
		args = args[2:]
	} else if len(args) > 0 && strings.HasPrefix(args[0], "--lang=") {
		explicitSet = true
		explicit = strings.TrimPrefix(args[0], "--lang=")
		args = args[1:]
	}
	if explicitSet && explicit == "" {
		return "", nil, fmt.Errorf("--lang requires a language code")
	}
	// Internal agent and version are machine interfaces, not localized commands.
	if len(args) > 0 && (args[0] == "serve" || args[0] == "serve-activated" || args[0] == "version" || args[0] == "--version" || args[0] == "build-templates") {
		return "en", args, nil
	}
	if explicit != "" && explicit != "auto" {
		if l := matchLocale(explicit); l != "" {
			return l, args, nil
		}
		return "", nil, fmt.Errorf("unsupported language %q; use --lang auto or --lang en", explicit)
	}
	if !explicitSet {
		if l := matchLocale(env("DOZEDESK_LANG")); l != "" {
			return l, args, nil
		}
	}
	// POSIX precedence; LANGUAGE is an ordered list of translations.
	if x := env("LC_ALL"); x != "" {
		if l := matchLocale(x); l != "" {
			return l, args, nil
		}
	}
	for _, x := range strings.Split(env("LANGUAGE"), ":") {
		if l := matchLocale(x); l != "" {
			return l, args, nil
		}
	}
	for _, k := range []string{"LC_MESSAGES", "LANG"} {
		if l := matchLocale(env(k)); l != "" {
			return l, args, nil
		}
	}
	if l := matchLocale(system()); l != "" {
		return l, args, nil
	}
	return "en", args, nil
}
func loadCLILanguage(lang string) error {
	cliMessages = nil
	if lang == "en" {
		return nil
	}
	b, e := assets.ReadFile("assets/cli-locales/" + lang + ".json")
	if e != nil {
		return e
	}
	var messages map[string]string
	if e = json.Unmarshal(b, &messages); e != nil {
		return e
	}
	// Shared UI terms reuse the existing catalog, at CLI invocation only.
	b, e = assets.ReadFile("assets/locales/" + lang + ".json")
	if e != nil {
		return e
	}
	var common map[string]string
	if e = json.Unmarshal(b, &common); e != nil {
		return e
	}
	for k, v := range common {
		if _, ok := messages[k]; !ok {
			messages[k] = v
		}
	}
	cliMessages = messages
	return nil
}
func cliText(key string) string {
	if v, ok := cliMessages[key]; ok {
		return v
	}
	return key
}
func initCLILanguage() error {
	lang, args, e := cliLanguage(os.Args[1:], os.Getenv, systemCLILocale)
	if e != nil {
		return e
	}
	if e = loadCLILanguage(lang); e != nil {
		return e
	}
	os.Args = append(os.Args[:1], args...)
	return nil
}
func printCLIHelp() {
	fmt.Println("DozeDesk " + version)
	for _, x := range [][2]string{
		{"install [--mode lan|tailscale|both] [--personalized|--generic]", "Choose transport"},
		{"pair [--personalized]", "New 15-minute QR / import page"},
		{"remote pair [--advanced] [--personalized]", "Pair DozeDesk web remote"},
		{"remote launcher | share-link URL-or-clear | devices | revoke ID | enable-media ID | disable-media ID", ""},
		{"media socket", "Local media socket"},
		{"status | doctor", "Read-only health check"},
		{"uninstall [--purge]", "Remove autostart (purge removes settings)"},
		{"serve", "Internal background agent"},
	} {
		fmt.Printf("  %s", x[0])
		if x[1] != "" {
			fmt.Printf(" — %s", cliText(x[1]))
		}
		fmt.Println()
	}
	fmt.Println(cliText("Language selection: --lang CODE or DOZEDESK_LANG=CODE"))
}

func cliFlagSet(name string) *flag.FlagSet {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), cliText("Usage:"), "dozedesk", name); f.PrintDefaults() }
	return f
}
