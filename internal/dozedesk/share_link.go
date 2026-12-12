package dozedesk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var appleShareURL = regexp.MustCompile(`^https://www\.icloud\.com/shortcuts/[a-fA-F0-9]{32}$`)

func shareLinkPath(dir string) string { return filepath.Join(dir, "icloud-share.json") }
func readShareLink(dir string) string {
	var x struct {
		URL string `json:"url"`
	}
	p := shareLinkPath(dir)
	if info, e := os.Stat(p); e != nil || info.Size() > 1024 {
		return ""
	}
	if readJSON(p, &x) != nil || !appleShareURL.MatchString(x.URL) {
		return ""
	}
	return x.URL
}
func setShareLink(dir string, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: dozedesk remote share-link <official iCloud URL|clear>")
	}
	if args[0] == "clear" {
		e := os.Remove(shareLinkPath(dir))
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if !appleShareURL.MatchString(args[0]) {
		return errors.New("expected https://www.icloud.com/shortcuts/<32 hex characters>")
	}
	if e := writeJSON(shareLinkPath(dir), M{"url": args[0]}); e != nil {
		return e
	}
	fmt.Println(cliText("iCloud share URL saved. Confirm that the shared shortcut contains only the panel launcher, not credentials."))
	return nil
}
