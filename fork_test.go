package lorca

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Behaviors this fork adds on top of zserge/lorca, keep them when syncing upstream

// UI exposes raw DevTools commands (used e.g. to set and read cookies)
var _ interface {
	Send(method string, params h) Value
} = UI(nil)

func TestForkDefaultArgs(t *testing.T) {
	for _, arg := range defaultChromeArgs {
		switch {
		case arg == "--enable-automation":
			// Shows "controlled by automated test software" bar, zserge/lorca#167
			t.Error("--enable-automation must stay disabled")
		case hasArg([]string{arg}, "--remote-allow-origins"):
			// The DevTools origin is allowed narrowly in newChromeWithArgs,
			// a default (e.g. "*") would disable that
			t.Errorf("%s must not be a default argument", arg)
		}
	}
}

func TestForkPreferencesProfile(t *testing.T) {
	// The profile disables password saving prompts
	dir := filepath.Join(t.TempDir(), "profile")
	if err := profill(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "Default", "Preferences"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, Preferences) {
		t.Errorf("unexpected preferences: %s", data)
	}
}

func TestForkHasArg(t *testing.T) {
	args := []string{"--headless", "--remote-allow-origins=*"}
	if !hasArg(args, "--headless") || !hasArg(args, "--remote-allow-origins") {
		t.Error("switches should be found with and without values")
	}
	if hasArg(args, "--remote") {
		t.Error("prefixes of other switches should not match")
	}
}

func TestForkSendAndClose(t *testing.T) {
	ui, err := New("", "", 480, 320, "--headless")
	if err != nil {
		t.Fatal(err)
	}
	if res := ui.Send("Network.getCookies", nil); res.Err() != nil {
		t.Error(res.Err())
	}
	if err := ui.Close(); err != nil {
		t.Error(err)
	}
	select {
	case <-ui.Done():
	default:
		t.Error("the browser process should have exited after Close")
	}
	// Close is safe to repeat
	if err := ui.Close(); err != nil {
		t.Error(err)
	}
}
