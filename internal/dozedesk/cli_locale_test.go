package dozedesk

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCLILocaleSelection(t *testing.T) {
	for _, c := range []struct {
		args         []string
		env          map[string]string
		system, want string
	}{
		{nil, map[string]string{"LC_ALL": "cs_CZ.UTF-8"}, "ja-JP", "cs"},
		{nil, map[string]string{"DOZEDESK_LANG": "zh-TW", "LANG": "en_US.UTF-8"}, "", "zh-Hant"},
		{[]string{"--lang", "zh_CN.UTF-8", "doctor"}, map[string]string{"LANG": "cs"}, "", "zh-Hans"},
		{[]string{"--lang=auto", "doctor"}, map[string]string{"DOZEDESK_LANG": "ja", "LANG": "de_DE.UTF-8"}, "", "de"},
		{nil, map[string]string{"LANGUAGE": "xx:fr:en"}, "", "fr"},
		{nil, nil, "ko-KR", "ko"},
		{nil, nil, "xx-XX", "en"},
		{[]string{"serve-activated"}, map[string]string{"DOZEDESK_LANG": "ar"}, "", "en"},
		{[]string{"--lang", "ar", "version"}, nil, "", "en"},
	} {
		got, _, e := cliLanguage(c.args, func(k string) string { return c.env[k] }, func() string { return c.system })
		if e != nil || got != c.want {
			t.Fatal(c, got, e)
		}
	}
	for _, args := range [][]string{{"--lang"}, {"--lang=xx"}, {"--lang="}} {
		if _, _, e := cliLanguage(args, func(string) string { return "" }, func() string { return "" }); e == nil {
			t.Fatal(args)
		}
	}
}
func TestCLICatalogParity(t *testing.T) {
	defer func() { cliMessages = nil }()
	var base map[string]string
	for _, lang := range []string{"en", "zh-Hans", "zh-Hant", "cs", "de", "es", "fr", "pt", "it", "ru", "ja", "ko", "ar", "hi", "pl", "tr"} {
		b, e := assets.ReadFile("assets/cli-locales/" + lang + ".json")
		if e != nil {
			t.Fatal(e)
		}
		var catalog map[string]string
		if e = json.Unmarshal(b, &catalog); e != nil {
			t.Fatal(e)
		}
		if lang == "en" {
			base = catalog
		}
		if len(catalog) != len(base) {
			t.Fatal(lang)
		}
		for key := range base {
			if strings.TrimSpace(catalog[key]) == "" {
				t.Fatal(lang, key)
			}
		}
		if e = loadCLILanguage(lang); e != nil {
			t.Fatal(e)
		}
		if cliText("Read-only health check") != catalog["Read-only health check"] {
			t.Fatal(lang)
		}
		if cliText("unknown technical diagnostic") != "unknown technical diagnostic" {
			t.Fatal("diagnostics modified")
		}
	}
}
