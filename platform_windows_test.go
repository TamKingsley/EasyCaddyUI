//go:build windows

package main

import (
	"strings"
	"testing"
)

func TestAppWindowArgsDisableEdgeSyncAndImplicitSignin(t *testing.T) {
	args := appWindowArgs("http://127.0.0.1:8090/", `C:\data\gui-profile-v2`)
	joined := strings.Join(args, "\n")
	for _, want := range []string{
		"--app=http://127.0.0.1:8090/",
		`--user-data-dir=C:\data\gui-profile-v2`,
		"--no-first-run",
		"--disable-sync",
		"msImplicitSignin",
		"FirstRunExperience",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q:\n%s", want, joined)
		}
	}
}
