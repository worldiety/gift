//go:build windows

package clipboard

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// These tests talk to the real clipboard of the Windows session they run in,
// so they are off unless GIFT_CLIPBOARD_WINDOWS=1:
//
//	set GIFT_CLIPBOARD_WINDOWS=1
//	go test ./clipboard/ -run Windows -v -count=1
//
// in cmd.exe, or $env:GIFT_CLIPBOARD_WINDOWS=1 in PowerShell. The gate is an
// environment variable rather than a build tag, for the reason given in
// clipboard_darwin_test.go. Each test puts the text that was on the clipboard
// back when it ends.

func requireWindowsClipboard(t *testing.T) winPlatform {
	t.Helper()
	if os.Getenv("GIFT_CLIPBOARD_WINDOWS") != "1" {
		t.Skip("set GIFT_CLIPBOARD_WINDOWS=1 to run this against the real clipboard; it overwrites and restores the clipboard of this session")
	}
	p, err := openPlatform(nil)
	if err != nil {
		t.Fatalf("opening the clipboard: %v", err)
	}
	w := p.(winPlatform)
	before, had, err := w.text()
	if err != nil {
		t.Fatalf("reading the clipboard before the test: %v", err)
	}
	if !had {
		if n, _, _ := procCountClipboardFormats.Call(); n > 0 {
			t.Skip("the clipboard holds something that is not text; this test would destroy it and " +
				"cannot put it back. Copy some text, or empty the clipboard, and run it again")
		}
	}
	t.Cleanup(func() {
		if had {
			if err := w.setText(before); err != nil {
				t.Errorf("putting the clipboard back: %v", err)
			}
			return
		}
		// It was empty, and leaving this test's text on it would be a change
		// nobody asked for.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := w.open(); err != nil {
			t.Errorf("emptying the clipboard again: %v", err)
			return
		}
		procEmptyClipboard.Call()
		procCloseClipboard.Call()
	})
	return w
}

var procCountClipboardFormats = winUser32.NewProc("CountClipboardFormats")

// powershell runs a command in Windows PowerShell, which is in every Windows
// since 7 and reaches the clipboard through .NET, not through this package.
func powershell(t *testing.T, cmd string, stdin string) string {
	t.Helper()
	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		"$u = [Text.UTF8Encoding]::new($false); [Console]::InputEncoding = $u; [Console]::OutputEncoding = $u; "+cmd)
	c.Stdin = strings.NewReader(stdin)
	out, err := c.Output()
	if err != nil {
		t.Fatalf("powershell %q: %v", cmd, err)
	}
	return string(out)
}

// TestWindowsRoundTripsThroughAnotherProcess writes with this package and
// reads with PowerShell, and the other way round, so that nothing passes
// because this package only agrees with itself.
func TestWindowsRoundTripsThroughAnotherProcess(t *testing.T) {
	w := requireWindowsClipboard(t)

	const written = "gift clipboard test: Grüße, 日本語, 🔑 and a \t tab"
	if err := w.setText(written); err != nil {
		t.Fatalf("setText: %v", err)
	}
	if got := strings.TrimRight(powershell(t, "Get-Clipboard -Raw", ""), "\r\n"); got != written {
		t.Fatalf("PowerShell, in another process, saw %q; want %q", got, written)
	}

	const token = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJnaWZ0In0.Q-9_x~Z/+="
	powershell(t, "Set-Clipboard -Value ([Console]::In.ReadToEnd())", token)
	got, ok, err := w.text()
	if err != nil || !ok {
		t.Fatalf("reading back what PowerShell wrote: %q, %v, %v", got, ok, err)
	}
	if got != token {
		t.Fatalf("read %q; want %q", got, token)
	}
}

// TestWindowsLinesCrossAsCRLF checks that a copy reaches Windows with CR LF
// and comes back with LF.
func TestWindowsLinesCrossAsCRLF(t *testing.T) {
	w := requireWindowsClipboard(t)

	if err := w.setText("one\ntwo"); err != nil {
		t.Fatal(err)
	}
	if got := powershell(t, "[Console]::Out.Write((Get-Clipboard -Raw))", ""); got != "one\r\ntwo" {
		t.Fatalf("PowerShell saw %q; want %q", got, "one\r\ntwo")
	}
	got, _, _ := w.text()
	if got != "one\ntwo" {
		t.Fatalf("read back %q; want %q", got, "one\ntwo")
	}
}

// TestWindowsHandlesTheEmptyString: copying nothing is a copy, as on the
// other platforms.
func TestWindowsHandlesTheEmptyString(t *testing.T) {
	w := requireWindowsClipboard(t)
	if err := w.setText(""); err != nil {
		t.Fatalf("setText(\"\"): %v", err)
	}
	got, ok, err := w.text()
	if err != nil || !ok || got != "" {
		t.Fatalf("after copying the empty string the clipboard reports %q, %v, %v; want \"\", true, nil", got, ok, err)
	}
}
