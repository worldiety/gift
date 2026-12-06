---
title: Kiosks and Raspberry Pi
weight: 14
---

gift is built for touchscreen kiosks and appliances as much as for the desktop. The target hardware is a Raspberry
Pi 4 or 5 behind a fixed screen: a photo booth, a terminal on a factory floor, a control panel in a housing. Such a
device shows the same screen for hours, runs without a desktop around it, and often has no hardware keyboard.

Nothing about a kiosk application is a different mode of gift. You write the same views. What changes is how you
configure the window and the frame loop in `backend.Config`, and which of gift's own replacements for desktop
services you place in the window: the [on-screen keyboard](../../components/dialogs/keyboard/) and the
[file picker](../../components/dialogs/file-picker/).

## A kiosk main

This is the shape of `main` for a kiosk application. Every line is explained in the sections below.

```go
package main

import (
	"fmt"
	"os"

	"github.com/worldiety/gift"
	backend "github.com/worldiety/gift/backend/ebiten"
	"github.com/worldiety/gift/font/inter"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/ui"
)

func main() {
	ui.SetDefaultFont(ui.MustFont(ui.FontQuery{Family: inter.Family}))
	ui.SetOnScreenKeyboard(nil, true)

	app := gift.New(gift.Options{Root: screen})
	err := backend.Run(app, backend.Config{
		Title:           "Photo booth",
		Width:           800,
		Height:          480,
		X11ClassName:    "photobooth",
		X11InstanceName: "photobooth",
		DrawOnDemand:    true,
		IdleTPS:         10,
		GlassQuality:    ui.Reduced,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "photobooth:", err)
		os.Exit(1)
	}
}

func screen(ctx *gift.Context) gift.View {
	return ui.Window(form(ctx), ui.OnScreenKeyboard()).Align(geom.Bottom)
}
```

`form` stands for your own view function. The font is set explicitly, as in every gift application; see
[Text and fonts](../text-and-fonts/).

## The frame loop

`backend.Run` drives the app with Ebitengine. Ebitengine calls two functions: Update on every *tick*, and Draw on
every display refresh. gift reads input, runs posted work, builds and lays out in Update, and paints the display list
in Draw. On a 60 Hz display both run sixty times a second, whether anything changed or not.

On a desktop that costs little. On a Raspberry Pi in a closed housing it is heat, and heat leads to thermal
throttling. Three fields of `backend.Config` take the load off. All three are off by default.

### DrawOnDemand

`DrawOnDemand: true` skips drawing a frame when nothing on the screen changed. The previous frame stays on the
screen. A frame is drawn only when

- the tree changed since the last paint (`gift.App.NeedsPaint`). A state write, a layout change, a hover or a press
  marks it, and so does every running animation, a blinking caret and a control transition,
- the renderer still has picture uploads that its per-frame budget deferred,
- the window changed size, or the frame is one of the first two.

Every other refresh is skipped. On an idle screen no frame is drawn at all until something changes. Ticks still run
at the full rate; that is what `IdleTPS` is for.

The flag relies on one rule: **nothing may appear on the screen without asking for a paint.** gift's own views keep
that rule. Your code keeps it as long as it changes the screen through state:

```go
// clock updates the time from a goroutine. Set ignores an unchanged value,
// so only a new minute marks the tree and draws a frame.
func clock(app *gift.App, now *gift.State[string]) {
	for t := range time.Tick(time.Second) {
		s := t.Format("15:04")
		app.Post(func() { now.Set(s) })
	}
}
```

A [custom painter](../custom-views/) that reads the clock itself must enroll with `PaintContext.Animate`. One that
changes its output silently shows the old frame until something else repaints. Without `DrawOnDemand` such a bug is
hidden by the next frame a sixtieth of a second later; with it, the bug becomes visible.

{{< callout type="warning" >}}
Anything that animates without end holds the backend at full rate for as long as it is mounted. The prime example is
an indeterminate [progress bar](../../components/basic/progress-bar/), `ui.ProgressBar(0).Indeterminate()`: it
re-arms its repaint from its own painter, also while it is scrolled out of view. Remove it from the tree when the
work is done.
{{< /callout >}}

### IdleTPS and IdleFrames

`IdleTPS` lowers the tick rate once `IdleFrames` consecutive ticks changed nothing. `IdleFrames` defaults to sixty,
about one second at the default rate. The first tick that changes something switches back to `TPS` at once.

Keep in mind what a slow tick means. Input is polled and posted work is run once per tick. At `IdleTPS: 10` the
first touch after a quiet period is noticed up to 100 ms later, and a closure passed to `App.Post` waits up to the
same time. The ticks after it run at the full rate again. Pick a value that still feels responsive on your device.

`IdleTPS` and `DrawOnDemand` are independent and meant to be combined: one lowers the update rate, the other skips
the drawing.

### DirectToScreen

Ebitengine hands Draw an offscreen image and copies it onto the real framebuffer afterwards. On a Raspberry Pi at
1920x1080 that copy is a full-screen pass of its own: measured on a Pi 400, one fill through the offscreen took
22.1 ms, the same fill straight into the final screen 14.8 ms.

`DirectToScreen: true` skips the copy and draws the display list into the final screen. gift still takes the
offscreen path for a frame whose offscreen and framebuffer differ in size, such as a letterboxed window, and for a
frame that the automation interface captures, because the framebuffer cannot be read back. It works together with
`DrawOnDemand`.

Measure on the device before and after you turn it on. The gain is the copy, so it matters most at large screen
sizes.

### TPS

`TPS` is the tick rate, the number of Update calls per second. Zero selects Ebitengine's default of sixty. It does
not set the frame rate: Ebitengine draws as often as the display and the driver allow. You rarely need to change it.

## Glass quality

The experimental [glass](../../components/styling/glass/) material has two levels. `ui.Reduced` is one composite pass
over an unblurred copy of the backdrop. `ui.Full` adds a blur chain. The default, `ui.Adaptive`, lets the backend
switch between them from the measured frame intervals and the glass area on screen.

`GlassQuality` in `backend.Config` pins one level for the whole run. A pinned level also overrides the level a single
material asks for with `ui.Glass().Quality(...)`. Pin a level on a device whose performance you know, so that the
look does not change part way through a session. A Raspberry Pi 4 may not reach the frame time target with `Full`;
`Reduced` is the safe choice there. Pin a level as well for any measurement you want to compare with another.

## The window

**Size.** `Width` and `Height` are the initial window size in logical pixels. Zero or less selects 1280x720. Set
them to the size of your panel, for example 800x480.

**Full screen and cursor.** `backend.Config` has no field for either. Call Ebitengine's own functions before
`backend.Run`. `cmd/gift-glassbench` calls `SetFullscreen` this way for its `-fullscreen` flag:

```go
import eb "github.com/hajimehoshi/ebiten/v2"

func fullscreen() {
	eb.SetFullscreen(true)
	eb.SetCursorMode(eb.CursorModeHidden)
}
```

This is the one place where a gift application imports Ebitengine directly.

**WM_CLASS.** `X11ClassName` and `X11InstanceName` set the class and instance names of the window on X11, including
XWayland. Empty selects Ebitengine's defaults, `Ebitengine-Application` and `ebitengine-application`. Desktop shells
such as GNOME and KDE match a window to its desktop entry by this class. With the defaults every gift application
carries the same class, so two of them are grouped as one in the panel. Set both to a name unique to your
application and put the class into the `StartupWMClass` key of its `.desktop` file.

**NoInput.** `NoInput: true` disables the input bridge: the window reads no mouse, keyboard or touch input. It exists
for measurement runs that a resting cursor must not disturb, and for a test harness that sends events into
`gift.App` itself. A kiosk application leaves it off.

**Density.** gift reads the device scale factor of the monitor and rounds it to a whole number. On a display that
reports 1, one logical pixel is one screen pixel. `Density` replaces it with a density of the program's own, which
may be a quarter step such as 1.75: gift then renders at the pixels of the screen, with one logical pixel 1.75 of
them, and nothing is scaled afterwards. A scale in `.wdygift/config.json` in the home directory, `{"scale": 2}`,
takes precedence over both the monitor and `Density`, and `backend.SetDensity` replaces all of them while the
program runs.

**Safe area.** A panel behind a bezel, or a television that overscans, hides a strip along its edges. `SafeArea`
declares that strip in logical pixels. A `ui.Window` that fills the window then lays its content out inside it, and
the bars of a `TabBar` and a `NavigationStack` paint out to the edge, as on a phone; `IgnoresSafeArea` on the window
turns that off. Zero, the default, is none. See [Android and iOS](../mobile/#the-safe-area).

## Raspberry Pi OS

The intended setup is **Raspberry Pi OS 64-bit** on a Raspberry Pi 4 or 5, with an X11 or XWayland session and
hardware-accelerated Mesa. gift needs a graphical session with GPU support.

**No CGO.** gift builds with `CGO_ENABLED=0`. You cross-compile the whole application on your development machine
and copy one binary to the Pi:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o photobooth ./cmd/photobooth
scp photobooth pi@kiosk.local:
```

The optional parts that talk to system libraries keep that property. They load the library at run time through
purego, and they degrade gracefully without it:

- **Clipboard.** Import `github.com/worldiety/gift/clipboard` for its side effect to exchange text with other
  programs. On Linux it needs libX11 and an X11 or XWayland session. Without the import, copy and paste work inside
  the process only.
- **Faster JPEG decoding.** For galleries of camera photos, install `libturbojpeg0` on the Pi and register the
  decoder explicitly. Without the library, `Register` returns false and `image/jpeg` stays in charge. See
  [Images](../images/).

```go
if turbojpeg.Register() { // github.com/worldiety/gift/asset/turbojpeg
	asset.RegisterDecoder(asset.MIMEJPEG, turbojpeg.Decoder{})
}
```

**Touch is read from the panel.** Under X11 and XWayland a touch screen reports to Ebitengine as a mouse with one
finger and no time stamps. The backend therefore reads the panel directly from `/dev/input`, which the default user
may as a member of the group `input`: every finger, so a pinch works, and every sample with its time, resampled to
the frame so that a dragged list moves without judder on a panel that samples at 50 Hz. The emulated mouse is
ignored while a finger is down. The panel reports where a finger is on the glass, which does not turn with the
picture: the kiosk tells the backend the rotation of the screen when it starts and when **Settings → Display** turns
it, and a program that turns the screen itself calls `backend.SetTouchscreenRotation` the same way. `backend.Config.Touchscreen` names the device or turns this `"off"`; see
[Gestures](../gestures/#touch-screens-on-linux). gift still cannot tell a kiosk from a desktop by the input, which is
why the on-screen keyboard has an explicit switch. The Touch Displays of the Raspberry Pi have no interrupt line and
are polled, by default every 17 ms, which the kernel rounds to 20 to 28 ms: fewer reports than frames. The kiosk
installs a udev rule that polls every touch screen with a `poll` attribute every 4 ms.

**Performance.** 1080p at 60 Hz on a Raspberry Pi is a target, not a verified guarantee. Measure on your device
with the `giftmetrics` build tag and `GIFT_METRICS=1`; see [Diagnostics](../diagnostics/). If you pass a `Logger` in `backend.Config`,
`backend.Run` logs on exit how many frames it drew and how many refreshes `DrawOnDemand` skipped. On an idle kiosk
the skipped refreshes outnumber the drawn frames by far; if they do not, something keeps marking the tree.
While something moves over a screen that otherwise stands still, an app shrinking into the dock or Control Center
coming down, the renderer draws the part that stands still once into a texture and starts each frame with it; the
report counts this as `still_hits` and `still_draws` among the layer counters. On a Raspberry Pi 5 with a
1200 x 1920 panel it halved the GPU time of a frame while Control Center is pulled.

## Kiosk features

### On-screen keyboard

A kiosk has no native keyboard to raise, so gift draws its own, with layouts for several languages, a digit row
and a symbol page. Its keys send the same events as a physical keyboard.

It takes two steps. Turn it on once in `main` with `ui.SetOnScreenKeyboard(nil, true)`. Place
`ui.OnScreenKeyboard()` as a direct child of the [Window](../../components/layout/window/) and align the window to
the bottom, as in the `main` above. From then on the keyboard comes up when a
[text field](../../components/basic/text-field/) takes the focus and goes away when it loses it. While it shows, the
other children of the window are laid out in the space above it, so a focused field and a submit button stay
visible.

The switch is off by default, because a keyboard that pops up on a developer's desktop is worse than none. You can tie
it to a command line flag that you set on the device only.

{{< api-funcs pkg="ui" names="SetOnScreenKeyboard,OnScreenKeyboardEnabled,OnScreenKeyboardHeight" >}}

The keyboard starts with the layout of the device's language. Where one visitor after another uses the kiosk and
chooses a language at the start, set that language as the hint with `ui.SetKeyboardHint(app, "fr")`: every field
of the visit then starts with the French layout, a visitor may switch the layout for one field with the language
key, and `ui.ResetKeyboard(app)` at the end of the visit, or after your timeout, brings back the default.

{{< api-funcs pkg="ui" names="SetKeyboardLanguages,SetKeyboardHint,ResetKeyboard" >}}

The [Keyboard](../../components/dialogs/keyboard/) page covers placement, modals, the languages and the cases in
which the keyboard covers content.

### File picker

There is no native file dialog on a full-screen kiosk. `ui/filepicker` is a picker made of gift views. It opens one
or several files, chooses a folder or picks a path to save to, and works with a finger as well as with a mouse. It
reads through an `fs.FS` that you choose, so the application decides what may be browsed:

```go
ui.Sheet(screen, filepicker.New(os.DirFS("/media/usb"), open, cancel).
	Mode(filepicker.OpenMulti).
	Extensions(".jpg", ".png")).
	Presented(picking).
	OnDismiss(cancel)
```

`os.DirFS("/media/usb")` exposes the USB stick and nothing else. The picker never writes, not even in save mode; it
only reports the path. Directories are read off the UI goroutine and shown in a
[virtual list](../../components/lists/virtual-list/), so large folders scroll smoothly. See
[File picker](../../components/dialogs/file-picker/).

## The device as a gift program

Package [`kiosk`](https://pkg.go.dev/github.com/worldiety/gift/kiosk) turns a gift program into the operating
system of its device, after iPadOS. The program brings its home screen and its apps; the kiosk brings what an
operating system would otherwise bring around them, and the settings of the device: Wi-Fi, Ethernet with fixed
addresses, the display, the storage, the date and time, software updates, the startup and a passcode. Everything
lives in the one binary.

```go
err := kiosk.Run(kiosk.Config{
	Name: "werkbank", Title: "Werkbank", Version: "1.0.0",
	Home: home,                                       // func(ctx *gift.Context, k *kiosk.Kiosk) gift.View
	Apps: []kiosk.App{
		{Title: "Counter", Icon: outline.ChartMixed, View: counter},
		{Title: "History", Icon: outline.ClipboardList, View: history},
	},
	Status:   status,                                 // the program's items in the status bar
	Controls: []kiosk.Control{{Title: "Machine", Icon: outline.Pause, On: paused, Action: pause}},
	Updates:  kiosk.Updates{System: true, Distribution: true, Release: true},
	PIN:      "2580",                                 // optional; without it the settings offer to set one
})
```

`kiosk.Run` opens the window and returns when it closes. What it shows is laid out like an iPad:

- **The status bar** at the top: the time and the date on the left, the program's items, Ethernet and Wi-Fi on
  the right.
- **Control Center**, pulled down from the status bar or opened with a tap on it: Wi-Fi, Ethernet, the dark
  appearance, the brightness, Settings, and the program's controls. A name opens its page of the settings. It
  follows the finger, goes on to whichever end it was thrown towards, and closes when it is pushed back up or
  its dark surround is tapped.
- **The home screen**: not a grid of icons, but the program's own view on a wallpaper, `Config.Home`, with
  whatever it wants to show at a glance. `Config.Wallpaper` replaces the gradient behind it.
- **The dock** at the bottom: the program's apps and Settings. An app grows out of its icon over the home screen.
  The bar at its bottom sends it back: swiped up, the picture of the app shrinks and follows the finger, and let
  go far enough up, or thrown, it goes back into its icon; short of that it returns, and a tap on the bar sends it
  back too. It stays mounted behind the home screen, so it shows what it showed when it is opened again. An app
  marked `Dark` draws on a dark background and gets a light status bar and home bar; one marked `Hidden` is not in
  the dock and is opened by the program.

`Kiosk.Open`, `Kiosk.Home`, `Kiosk.OpenSettings` and `Kiosk.ShowControlCenter` do the same from the program. The
[kiosk example](../../examples/example-kiosk/) is this program, with screenshots of both layouts.

### Guided access

For guests, at a party or at a counter, `Kiosk.StartGuidedAccess` keeps the kiosk on one app, after Guided Access
of iOS. The app fills the screen, with the status bar if `GuidedAccess.StatusBar` keeps it; there is no dock and no
home bar, and neither the other apps nor the settings can be reached. Control Center still comes down from the top
edge, with nothing but the time, the program's controls marked `Control.Guided`, and a button that ends guided
access (`GuidedAccess.End` names it). Each asks for the passcode first, every time, and Control Center closes before
a control runs, so that what it opens is in sight. Without a passcode, ending only asks whether to end, so a device
that guests use needs one. It lasts until it is ended or the program ends:

```go
kiosk.App{Title: "Party", Hidden: true, Dark: true, View: party}            // not in the dock
kiosk.Control{Title: "Care", Icon: outline.Users, Guided: true, Action: care} // behind the code
// ...
k.StartGuidedAccess(2, kiosk.GuidedAccess{StatusBar: true, End: "End the Party"})
```

A program that keeps a code of its own, with its own rules for it, passes `GuidedAccess.Digits` and
`GuidedAccess.Unlock`, which checks a code beside the user interface and returns the error to show for a wrong one.
`GuidedAccess.Ended` tells the program when guided access ended through Control Center.

### The program's frame

What a program needs beside its home screen and its apps:

- `Config.Overlay` is a layer of the program over the whole screen, above the apps and the status bar and below
  Control Center, in guided access too: where it presents its sheets and messages. It must let through what it
  does not cover, as a `ui.Modal` with nothing presented does.
- `Config.Root` is called at the start of every build of the kiosk's root: where the program makes the states that
  its home screen, its apps and its overlay share.
- `Config.Theme` gives the program's theme for the appearance in force. The kiosk asks again when the appearance
  or guided access changes, so a program can have a theme of its own for guided access.
- `Kiosk.Appearance` is what the settings chose in **Display**: light, dark, or automatic, which is dark from 8 pm to
  7 am, and the tint of glass or reduced transparency. `Kiosk.GlassBackground` is a surface of glass as they want
  it.
- `Config.Start` gets the `gift.App` before the window opens, an image pipeline needs it, and `Config.Window`
  adjusts the configuration of the window, with a handler of every tick, say.

### Setup and language

A new device greets with a setup, as an iPad does with "Hello", before anything else: by default one screen that
asks for the language, the languages of `Config.Languages` (German and English unless set) each in its own name.
The choice is the language of the device at once and is kept in the data directory; the device then starts into its
home screen and does not ask again, until a factory reset. **General → Language** changes it later. A program brings
its own steps in `Config.Setup.Steps`, with `kiosk.LanguageStep()` among them where it wants that choice;
`Kiosk.SetupScreen` lays a step out as the kiosk's own are, and `Config.Setup.Off` leaves the setup out.

The language of the device is the language of gift as a whole, `ui.SetLanguage`: the kiosk, gift's own texts —
the file picker, the names of months, the captions of the on-screen keyboard — and the layout the keyboard starts
with. They speak English and German, through [`github.com/worldiety/i18n`](https://github.com/worldiety/i18n);
the texts are resources in `i18n.Default` under keys that begin with `gift.`, so a program adds a language or
changes a text there, and `Kiosk.Bundle` and `ui.Texts` give it the bundle of the same language for its own texts.
Before the device chose, it speaks `Config.Language`, or the language of the system's locale, or English. A device
in a language gift has no texts in, French say, shows English texts and still types on a French keyboard.

The language of a visit is another thing: a program that lets a visitor choose one shows its own texts in it and
hands it to the keyboard with `ui.SetKeyboardHint`, which ends with the visit, and the device keeps its language.

### Installation and updates

There is one way to install a gift program as the kiosk of a device and to keep it up to date: the kiosk
installer, `cmd/kiosk-installer`. It installs the program from its Git repository and brings it up to date at every
start of the device. On a fresh Raspberry Pi OS with Go installed
(`sudo apt install golang-go` is enough; the toolchain of the program's `go.mod` comes by itself):

```bash
sudo go run github.com/worldiety/gift/cmd/kiosk-installer@latest github.com/owner/app/cmd/app install
```

`github.com/owner/app/cmd/app@stable` follows a branch other than the default one; `-repo` and `-dir` name the
repository and the directory of the package when the path of the package does not lead there. The installer:

1. installs what a kiosk of gift needs: labwc, Xwayland, wlr-randr, swaybg and OpenGL;
2. copies itself to `/usr/local/sbin/gift-kiosk-installer` and writes its unit `gift-kiosk-installer.service`;
3. clones the repository to `/var/lib/gift-kiosk-installer/src`, installs the packages that the program's
   `install.yml` names, builds the program and runs the `post_script` of `install.yml`;
4. installs the program as the kiosk: the binary goes to `/usr/local/bin/<name>`, and a systemd unit
   `<name>-kiosk.service` takes the place of the display manager. That unit runs the labwc compositor with the
   program as its only client, as root, on the first virtual terminal, so the program can watch, repair and
   configure the system. The session hides the mouse cursor, which a touch screen has no use for and which would
   otherwise stand where the last finger lifted: `/etc/<name>/icons` holds a cursor theme whose every cursor is one
   transparent pixel, and the session's environment names it in `XCURSOR_PATH` and `XCURSOR_THEME`. Then the
   installer enables its own unit and restarts the device.

At every start the kiosk's session shows the background of `install.yml` at once, while
`gift-kiosk-installer.service` fetches the branch. When it moved, the unit resets the checkout to it, installs the
packages, builds, runs the `post_script` and installs the new program; only then does the session start the
program. A failed update, or one without a network, leaves the installed program as it was. The program and the
installer run as root, without a sandbox.

Meanwhile the lower third of the background says what happens — "Checking for updates …", "Building werkbank.
This takes a few minutes …", "Starting werkbank …" — in the language the device was set up in, or else in that of
the system's locale. A program whose `install.yml` names no background gets gift's own: a dark night with soft
lights in teal, violet, blue and rose, drawn for each screen at its own pixels.

The device looks like the kiosk from the moment it starts. On a system with Plymouth the installer makes the
background the boot splash (the theme `gift-kiosk`, put into the initramfs), and on a Raspberry Pi the kernel's
command line gets the turn of the screen as its panel orientation, `video=DSI-2:panel_orientation=left_side_up` say,
so that the console and the splash are upright from the start. Both follow when **Settings → Display** turns the
screen, from the next start; `gift-kiosk-installer uninstall` returns them to Raspberry Pi OS's own.

`install.yml` lies beside the main package. Every part of it is optional:

```yaml
name: werkbank              # /usr/local/bin/werkbank and werkbank-kiosk.service; else the directory
packages:                   # apt; a map by package manager, apt: [...], works too
  - cups
  - libturbojpeg0
build:
  tags: [kiosk]
  ldflags: -s -w
  env: {CGO_ENABLED: "1"}
orientation: landscape      # an upright panel starts turned; Settings → Display turns it later
args: [-lang, de]           # what the program is started with
env: {WERKBANK_DATA_DIR: /var/lib/werkbank}
session:                    # beside the program in the kiosk's session, ending with it
  - /usr/local/bin/werkbank-displays
background:                 # relative to install.yml; each screen gets the closest in shape and size
  - img/background-16x9.jpg
  - img/background-9x16.jpg
post_script:                # bash, as root, in this directory, after every new build; stops at the first error
  - install -m 0644 polkit/50-werkbank.rules /etc/polkit-1/rules.d/
```

The installer brings itself up to date too: when the program requires a newer gift in its `go.mod` than the
installer on the device is, the update builds that installer first and goes on as it. A program that uses a part of
`install.yml` that a newer gift brought raises gift, and its devices follow. A version just pushed can take a while
to show up as `@latest` at the module proxy; `kiosk-installer@<commit>` takes it at once.

What belongs to one device and not into the repository, a token or the name of a printer, goes into
`/etc/default/<name>` as `KEY=value` lines; it is read at every start of the program, over the `env` of
`install.yml`, and the commands of `session` see it too.

The `post_script` runs at the installation and after every update that builds a new revision, so it must be
repeatable. It sees `GIFT_KIOSK_NAME`, `GIFT_KIOSK_PROGRAM`, the program just built, and `GIFT_KIOSK_SOURCE`, the
checkout. `sudo gift-kiosk-installer status` shows what is installed, `sudo gift-kiosk-installer update -restart`
updates from a shell and restarts the kiosk, and `sudo gift-kiosk-installer uninstall` removes the kiosk and the
installer and returns to the desktop; the packages stay. The [kiosk example](../../examples/example-kiosk/) has an
`install.yml`.

In the settings of the kiosk, **General → Software Update** shows where the program comes from and the revision
installed, and restarts the device to update it; **General → Startup** switches between the kiosk and the desktop,
at the next start or at once, and on a device without the kiosk it shows the command that installs this program.

### Two layouts

A screen of 5 inches or less gets the layout of an iPhone: a smaller status bar and dock, icons without their
names, and in the settings the list, with each page pushed onto it. A screen of 7 inches or more gets the layout
of an iPad, with the list of the settings beside the page. The kiosk chooses by the width of the window, 680
logical pixels; `Config.SizeClass` fixes it, and `Kiosk.SizeClass` tells a home screen or an app which it is.

### Scale

As the kiosk, the program chooses the density by how fine the panel is: one logical pixel to every 1/132 inch, the
1x of an iPad, rounded to a quarter, so that the 44 points of a finger are a little over 8 millimetres on every
panel. A 7 inch panel of 800 × 480 pixels is density 1, a 10 inch one of 1280 × 800 is 1.25, and a 10 inch one of
1920 × 1200 and 226 pixels per inch is 1.75, a 1097 × 686 screen. The shorter side of the screen keeps at least
360 logical pixels, so the 1280 × 720 pixels of a 5 inch Touch Display 2 are a 640 × 360 screen at density 2.

**Settings → Display → Scale** offers two quarters on either side of that, as macOS offers "Larger Text" and
"More Space": on the 10 inch panel of 1920 × 1200 from 125 % to 225 %, with the size the screen then looks like
under it. The choice takes effect at once and is kept; the one of the panel is kept as none, so that another panel
gets its own. A density in quarter steps is rendered at the pixels of the panel, without a framebuffer to resample,
and costs the GPU nothing beyond the panel's own pixels; what a fractional one costs is an edge that falls between
two pixels and is antialiased there. Lay a program out for the logical size the kiosk hands it and leave the
density to the kiosk: a program that enlarges its own sizes by the pixels per inch enlarges them twice.

### The system behind it

Package [`kiosk/system`](https://pkg.go.dev/github.com/worldiety/gift/kiosk/system) is the operating system as the
settings need it, and a program can use it on its own:

- **Raspberry Pi OS** (Debian 13) and **Ubuntu 26.04 LTS** through the services of the system on D-Bus:
  NetworkManager for the network, systemd for the name, the clock, the power and the units, and `apt-get` for
  updates. A change of an IPv4 address runs under a checkpoint of NetworkManager and is undone after a minute
  unless the settings keep it, so a wrong address cannot cut a device off for good.
- **macOS** read only: what the Mac is, its storage and its network.
- **`system.Simulated`**, a Raspberry Pi that only pretends, for tests and demos.

The updates of the system are allowed by the program, each a section of **General → Software Update**:

- `Updates.System`, **System Packages**: `apt-get update`, then the newer versions of the installed packages with
  `apt-get upgrade --with-new-pkgs`, as `apt upgrade` does. No package is removed; what would need more, a new
  kernel whose packages have other names say, waits for the distribution upgrade.
- `Updates.Distribution`, **Distribution Upgrade**: `apt-get dist-upgrade`, which also installs and removes what the
  changed dependencies of the system ask for. Raspberry Pi calls it full-upgrade and recommends it to keep
  Raspberry Pi OS up to date. The list shows what it installs and what it removes.
- `Updates.Release` for an upgrade to the next release where the system supports one in place, which is Ubuntu;
  Raspberry Pi OS is upgraded by installing a new image.

Before it installs anything, each asks with a warning: updates can be wise for the security of the system, and
can also make it incompatible with the program and its apps; the distribution upgrade warns that the program may
no longer start. During the installation the device does not restart or power off, root included. The program
itself is updated by the kiosk installer, see [Installation and updates](#installation-and-updates).

### Factory settings

**General → Reset to Factory Settings** deletes the private directory of the program, `Config.DataDir`, with its
data, the settings of the kiosk and the passcode, after a warning, and restarts the device. What the system keeps
stays: the networks it knows, the name of the device, its clock. The kiosk leaves a mark in the emptied directory,
and the next start empties it once more before anything opens a file in it, so that nothing the program wrote while
it shut down survives. `kiosk.New` does that; a program that opens its data before `kiosk.Run` calls
`kiosk.ResetIfRequested(dataDir)` first.

### The passcode

A passcode of 4 or 6 digits protects the settings, or only some of their areas (`Config.Protect`), and with them
the switches of Control Center that change those areas, and the apps and controls of the program marked
`Protected`. It is either set
by the program and cannot be changed, or set on the device in **Passcode**, where it is kept as a PBKDF2 hash.
After four wrong attempts it waits, as iOS does, a minute and then longer each time, and a restart does not reset
the count.

## Pitfalls

- **Benchmarks.** `DrawOnDemand`, `IdleTPS` and adaptive glass change what a frame-time measurement means. A
  benchmark of a still scene with `DrawOnDemand` takes the draw time only of the frames that were drawn, but a
  frame interval for every display refresh. State the settings with
  every number, and pin `GlassQuality`.
- **Silent painters.** With `DrawOnDemand`, a painter that changes its output without asking for a paint shows a
  stale frame. Change the screen through state, or enroll with `PaintContext.Animate`.
- **Endless animations.** An indeterminate progress bar or any view that re-arms its animation every frame keeps
  the device at full rate and full draw. A timer of `After` does not: it keeps the device drawing only for the last
  quarter second before it fires, so a clock that waits for the next minute costs nothing meanwhile.
- **Glass over a gradient.** Glass over an opaque picture blurs the picture once and keeps it; glass over anything
  else reads the screen back every frame, which on the tile based GPU of a Raspberry Pi costs milliseconds per pane.
  Put a picture behind glass that covers much of the screen. The default wallpaper of the kiosk is a gradient drawn
  as a picture for this reason.
- **Keyboard placement.** The keyboard must be a *direct* child of the window or a [ZStack](../../components/layout/zstack/).
  Wrapped in another container, the window cannot recognize it and does not make room for it.
- **Automation in production.** Never ship a kiosk binary built with `-tags giftauto`. It opens an unauthenticated
  local interface for input and screen capture. See [Testing](../testing/).

## Related

- [Keyboard](../../components/dialogs/keyboard/), [File picker](../../components/dialogs/file-picker/),
  [Glass](../../components/styling/glass/)
- [Input and focus](../input-and-focus/), [Animation](../animation/), [Concurrency](../concurrency/),
  [Diagnostics](../diagnostics/)
- [example-gallery](../../examples/example-gallery/) for an image-heavy kiosk screen,
  [example-effects](../../examples/example-effects/) for glass quality levels
- [`backend/ebiten` on pkg.go.dev](https://pkg.go.dev/github.com/worldiety/gift/backend/ebiten#Config) for every
  field of `Config`
- [example-kiosk](../../examples/example-kiosk/), a counter for a workbench with the settings of its device;
  `-simulate` runs it on any machine
