package dozedesk

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func systemCLILocale() string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleLocale").Output()
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
