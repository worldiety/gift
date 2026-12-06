package system

import (
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"golang.org/x/text/language"
)

// The files of a kiosk, rendered apart from writing them so that they are
// tested on any platform.
//
//	/usr/local/bin/<name>                     the program
//	/etc/<name>/kiosk.conf                    what the kiosk remembers
//	/etc/<name>/labwc/rc.xml                  the compositor: no decorations, no keys, touch as mouse
//	/etc/<name>/labwc/autostart               turns the screen as the settings say
//	/etc/<name>/labwc/environment             the keyboard layout
//	/etc/<name>/backgrounds/                  the pictures behind the program
//	/etc/<name>/icons/                        a cursor theme without a cursor
//	/etc/systemd/system/<name>-kiosk.service  the kiosk, in the place of the display manager
//	/etc/udev/rules.d/70-gift-kiosk-touch.rules  a polled touch screen reports every 4 ms

// kioskMarker is the first line of every file the kiosk writes, by which
// [System.Startup] finds the unit again.
const kioskMarker = "# Written by the kiosk of gift (github.com/worldiety/gift/kiosk/system)."

// kioskEnv is set for the program the kiosk starts, so that it knows it is
// the kiosk; its value is the name of the kiosk.
const kioskEnv = "GIFT_KIOSK"

func unitName(name string) string    { return name + "-kiosk.service" }
func unitPath(name string) string    { return "/etc/systemd/system/" + unitName(name) }
func configDir(name string) string   { return "/etc/" + name }
func programPath(name string) string { return "/usr/local/bin/" + name }

// renderUnit is the systemd unit of a kiosk. It takes the place of the
// display manager through its alias, so that enabling it disables the one of
// the desktop, and runs labwc as root on the first virtual terminal, in a
// session of its own that logind gives the seat to. labwc ends when the
// program ends, and the unit starts both again, as often as it takes: a
// kiosk has nothing else to show. With a launcher, the session runs the
// launcher with the program and its arguments.
func renderUnit(name string, launcher, args []string) string {
	cmd := shellQuote(slices.Concat(launcher, []string{programPath(name)}, args))
	return kioskMarker + `
# The kiosk of ` + name + `: it takes the place of the display manager and
# runs the program full screen, as root. Turn it off and the display manager
# of the desktop on again to boot into the desktop.
[Unit]
Description=Kiosk of ` + name + `
After=systemd-user-sessions.service plymouth-quit-wait.service getty@tty1.service
Conflicts=getty@tty1.service
StartLimitIntervalSec=0

[Service]
Type=simple
User=root
PAMName=login
TTYPath=/dev/tty1
TTYReset=yes
TTYVHangup=yes
TTYVTDisallocate=yes
StandardInput=tty-fail
StandardOutput=journal
StandardError=journal
UtmpIdentifier=tty1
UtmpMode=user
Environment=` + kioskEnv + `=` + name + `
Environment=XDG_SESSION_TYPE=wayland
Environment=WLR_DRM_FORCE_LIBLIFTOFF=1
# logind gives the seat to the session of the terminal in front; when the
# kiosk starts while the desktop is in front on its own terminal, labwc
# would wait for the seat until somebody switched.
ExecStartPre=-/usr/bin/chvt 1
ExecStart=/usr/bin/labwc --config-dir ` + configDir(name) + `/labwc --session ` + systemdQuote(cmd) + `
Restart=always
RestartSec=2

[Install]
Alias=display-manager.service
WantedBy=graphical.target
`
}

// TouchRulePath is the udev rule of a kiosk for its touch screen; see
// [renderTouchRule].
const TouchRulePath = "/etc/udev/rules.d/70-gift-kiosk-touch.rules"

// renderTouchRule makes a touch screen that the kernel polls report every
// 4 ms instead of every 17. The Touch Displays of the Raspberry Pi have no
// interrupt line on their DSI connector and are polled; the kernel counts in
// steps of 4 ms, so 17 came out as 20 to 28 ms, fewer reports than frames,
// and a list under a finger moved by one step and by two in turn. A screen
// with an interrupt has no poll attribute and is left alone.
func renderTouchRule() string {
	return kioskMarker + `
# Polled touch screens report every 4 ms instead of 17.
ACTION=="add|change", SUBSYSTEM=="input", KERNEL=="input[0-9]*", ENV{ID_INPUT_TOUCHSCREEN}=="1", TEST=="poll", ATTR{poll}="4"
`
}

// renderRCXML is the labwc configuration of a kiosk: no window decorations,
// no menus and no key bindings, which would otherwise open a terminal, and
// every touch screen sent as a mouse to output, if one is named, since an
// X11 program under Xwayland only understands the mouse.
func renderRCXML(output string) string {
	touch := `<touch mouseEmulation="yes"/>`
	if output != "" {
		touch = `<touch mapToOutput="` + xmlEscape(output) + `" mouseEmulation="yes"/>`
	}
	return `<?xml version="1.0"?>
<!-- ` + strings.TrimPrefix(kioskMarker, "# ") + ` -->
<labwc_config>
  <core><decoration>server</decoration><gap>0</gap></core>
  <windowRules>
    <windowRule identifier="*" serverDecoration="no"><action name="Maximize"/></windowRule>
  </windowRules>
  <keyboard><default>no</default><keybind key="W-F12"><action name="None"/></keybind></keyboard>
  <mouse><default>no</default>
    <context name="Client"><mousebind button="Left" action="Press"><action name="Focus"/></mousebind></context>
  </mouse>
  ` + touch + `
</labwc_config>
`
}

// renderAutostart is the labwc autostart of a kiosk: it turns the screen as
// the settings say before the program draws its first frame, and then
// draws the background, a line of [renderBackground].
func renderAutostart(output string, r Rotation, background string) string {
	s := kioskMarker + "\n"
	if output != "" {
		s += fmt.Sprintf("wlr-randr --output %s --transform %s\n", shellQuote([]string{output}), transformOf(r))
	}
	if background != "" {
		s += background + "\n"
	}
	return s
}

// renderEnvironment is the labwc environment of a kiosk: the keyboard
// layout of the console, which a desktop would take from its own settings,
// and the hidden cursor theme in cursors; see cursor.go.
func renderEnvironment(keyboard map[string]string, cursors string) string {
	s := kioskMarker + "\n"
	if cursors != "" {
		s += "XCURSOR_PATH=" + cursors + "\nXCURSOR_THEME=" + hiddenTheme + "\n"
	}
	for _, k := range []string{"XKBMODEL", "XKBLAYOUT", "XKBVARIANT", "XKBOPTIONS"} {
		if v := keyboard[k]; v != "" {
			s += "XKB_DEFAULT_" + strings.TrimPrefix(k, "XKB") + "=" + v + "\n"
		}
	}
	return s
}

// transformOf is the name wlr-randr gives a rotation.
func transformOf(r Rotation) string {
	switch r {
	case Rotate90, Rotate180, Rotate270:
		return fmt.Sprint(int(r))
	}
	return "normal"
}

// parseUnit returns the program a kiosk unit starts, from its ExecStart.
func parseUnit(s string) (exe string, ok bool) {
	if !strings.HasPrefix(s, kioskMarker) {
		return "", false
	}
	for _, line := range strings.Split(s, "\n") {
		if v, found := strings.CutPrefix(line, "Environment="+kioskEnv+"="); found {
			return programPath(path.Base(strings.TrimSpace(v))), true
		}
	}
	return "", true
}

// shellQuote joins args into one command line for a shell, each argument in
// single quotes unless it needs none.
func shellQuote(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a != "" && strings.Trim(a, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./=:,+") == "" {
			out[i] = a
			continue
		}
		out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(out, " ")
}

// systemdQuote quotes s as one argument of an ExecStart line.
func systemdQuote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$")
	return `"` + r.Replace(s) + `"`
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func rotationOf(s string) Rotation {
	switch s {
	case "90":
		return Rotate90
	case "180":
		return Rotate180
	case "270":
		return Rotate270
	}
	return Rotate0
}

func renderKeyFile(m map[string]string) string {
	s := kioskMarker + "\n"
	for _, k := range []string{"desktop", "output", "rotation", "language"} {
		if v := m[k]; v != "" {
			s += k + "=" + v + "\n"
		}
	}
	return s
}

// SetKioskLanguage keeps tag as the language of the installed kiosk name in
// its configuration, where the installer reads it to speak it while it
// brings the kiosk up to date. A kiosk that is not installed, or not as
// root, has none to keep it in, and this does nothing.
func SetKioskLanguage(name string, tag language.Tag) error {
	p := configDir(name) + "/kiosk.conf"
	b, err := os.ReadFile(p)
	if err != nil || !strings.HasPrefix(string(b), kioskMarker) {
		return nil
	}
	conf := parseKeyFile(string(b))
	if conf["language"] == tag.String() {
		return nil
	}
	conf["language"] = tag.String()
	tmp := p + ".new"
	if err := os.WriteFile(tmp, []byte(renderKeyFile(conf)), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// KioskLanguage returns the language SetKioskLanguage kept for the kiosk
// name, or [language.Und].
func KioskLanguage(name string) language.Tag {
	b, err := os.ReadFile(configDir(name) + "/kiosk.conf")
	if err != nil {
		return language.Und
	}
	t, err := language.Parse(parseKeyFile(string(b))["language"])
	if err != nil {
		return language.Und
	}
	return t
}
