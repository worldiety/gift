//go:build linux && sailfish

// Command example-sailfish is a gift application embedded in a native host on
// SailfishOS: a counter with a button and a text field, drawn by gift into
// the framebuffer the host binds. The host implements sailfish/shim/gift_host.h:
// the Qt Quick / Silica host of sailfish/shim/qt on a device, the headless EGL
// host of sailfish/shim/headless in tests. Both layouts of gift_host.h work:
//
// Layout C, a library the host's executable loads (the Sailfish OS package
// harbour-giftdemo; see sailfish/scripts/build-rpm.sh):
//
//	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -tags sailfish -buildmode=c-shared -o libgiftapp.so ./cmd/example-sailfish
//
// Layout A, an executable that loads the host library (see
// sailfish/scripts/build-headless-test.sh):
//
//	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags sailfish ./cmd/example-sailfish
//
// The build needs the patched Ebitengine; see sailfish/scripts.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/font/inter"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/sailfish/host"
	"github.com/worldiety/gift/ui"
)

func options() host.Options {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	return host.Options{Logger: log}
}

// Layout C: the host calls gift_app_init, which runs the registered app; main
// does not run in a library.
func init() { host.Register(newApp, options()) }

// Layout A: the program is the process and loads the host.
func main() {
	code, err := host.Run(newApp, options())
	if err != nil {
		fmt.Fprintln(os.Stderr, "example-sailfish:", err)
	}
	os.Exit(code)
}

// newApp runs on the goroutine that drives the App, which is not main's; see
// backend.NewGame. It installs the font and the theme, as a desktop main would.
func newApp() *gift.App {
	ui.SetDefaultFont(ui.MustFont(ui.FontQuery{Family: inter.Family}))
	app := gift.New(gift.Options{Root: root})
	ui.SetTheme(app, ui.DarkTheme())
	return app
}

func root(ctx *gift.Context) gift.View {
	count := ctx.State("count", 0)
	greeting := ctx.State("greeting", "")
	submits := ctx.State("submits", 0)
	n := ctx.Read(count)
	name := ui.Editor(ctx, "name", "")

	hello := "Type your name above"
	if g := ctx.Read(greeting); g != "" {
		hello = "Hello, " + g + "!"
	}

	return ui.Window(ui.VStack(
		ui.Text("gift on Sailfish OS").FontSize(30),
		ui.Text("rendered by Go into the host's GL context").
			FontSize(15).Foreground(ui.ColorSecondaryLabel),
		ui.Text(strconv.Itoa(n)).FontSize(120),
		ui.Text("taps").FontSize(18).Foreground(ui.ColorSecondaryLabel),
		ui.Button(ui.Text("Tap me").FontSize(24), func() {
			count.Set(count.Get() + 1)
		}).Frame(260, 72),
		ui.TextField(name).Placeholder("Your name").
			OnChange(func(s string) { greeting.Set(s) }).
			OnSubmit(func(string) { submits.Set(submits.Get() + 1) }).Frame(360, 56),
		ui.Text(hello).FontSize(20),
		// The keyboard's Enter arrives as a key and submits the field.
		ui.Text("Enter pressed: "+strconv.Itoa(ctx.Read(submits))).
			FontSize(15).Foreground(ui.ColorSecondaryLabel),
	).Gap(28).Padding(40).Align(geom.Alignment{X: 0.5})).Align(geom.Top)
}
