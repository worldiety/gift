// Command kiosk-installer installs a gift program from its repository as the
// kiosk of a Linux device, and brings it up to date at every start.
//
// On a fresh Raspberry Pi OS, with Go installed:
//
//	sudo go run github.com/worldiety/gift/cmd/kiosk-installer@latest example.com/app/cmd/app install
//
// The package may name a branch, example.com/app/cmd/app@stable; without
// one the installer follows the default branch of the repository. It
// prepares the system for the kiosk (labwc, Xwayland, swaybg, OpenGL),
// copies itself to /usr/local/sbin/gift-kiosk-installer, clones the
// repository, installs the packages the program's install.yml names, builds
// the program, runs the post_script of install.yml, installs the program
// as the kiosk of package [github.com/worldiety/gift/kiosk/system] in the
// place of the desktop, enables the unit gift-kiosk-installer.service and
// restarts the device.
//
// At every start that unit fetches the branch and, if it moved, resets the
// checkout to it, installs the packages, builds, runs the post_script and
// installs the new program. Meanwhile the kiosk's session shows the
// background of install.yml: the session's launcher starts the program only
// when the update is done. A failed update leaves the installed program as
// it was.
//
// The install.yml beside the main package, every part optional:
//
//	name: werkbank              # /usr/local/bin/werkbank, werkbank-kiosk.service
//	packages:                   # installed before the build; a map by package manager also works
//	  - cups
//	  - libturbojpeg0
//	build:
//	  tags: [kiosk]
//	  ldflags: -s -w
//	  env: {CGO_ENABLED: "1"}
//	orientation: landscape      # an upright panel starts turned; Settings → Display turns it later
//	args: [-lang, de]           # the arguments of the program
//	env: {WERKBANK_DATA_DIR: /var/lib/werkbank}
//	session:                    # beside the program in the kiosk's session, ending with it
//	  - /usr/local/bin/werkbank-displays
//	background:                 # each screen gets the one closest to its shape and size
//	  - img/background-16x9.jpg
//	  - img/background-9x16.jpg
//	post_script:                # bash, as root, in this directory, after every new build
//	  - install -m 0644 polkit/50-werkbank.rules /etc/polkit-1/rules.d/
//
// The installer brings itself up to date as well: when the program
// requires a newer gift in its go.mod than the installer is, it builds the
// installer of that version first and goes on as that one. A part of
// install.yml that a newer gift knows thus reaches devices installed
// before, when the program raises gift.
//
// What belongs to one device and not into the repository, a token or the
// name of a printer, goes into /etc/default/<name> as KEY=value lines; the
// launcher reads the file at every start of the program, over the env of
// install.yml.
//
// The program and the installer run as root, without a sandbox, as the
// kiosk of gift does.
//
// The other commands:
//
//	gift-kiosk-installer update [-restart]   what the unit runs at every start
//	gift-kiosk-installer status              what is installed
//	gift-kiosk-installer repair              takes back what a package took from the kiosk
//	gift-kiosk-installer uninstall [-keep]   removes the kiosk and the installer
//	gift-kiosk-installer launch PROGRAM ...  the session's launcher
//
// An upgrade of the system may take something from the kiosk: on Raspberry
// Pi OS the script of the package lightdm points display-manager.service
// at lightdm again, and the device starts its login beside the kiosk, and
// the one of rpd-plym-splash puts its own theme back into Plymouth. repair
// takes it back. apt runs it after every run of dpkg, through a hook the
// installer puts into /etc/apt/apt.conf.d, the update runs it at every
// start, and the kiosk after the updates it installs itself.
//
// The installer knows apt, so Debian, Raspberry Pi OS and Ubuntu.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	var err error
	switch args[0] {
	case "update":
		err = cmdUpdate(args[1:])
	case "launch":
		err = cmdLaunch(args[1:])
	case "status":
		err = cmdStatus(args[1:])
	case "uninstall":
		err = cmdUninstall(args[1:])
	case "repair":
		err = cmdRepair(args[1:])
	case "help", "-h", "-help", "--help":
		usage()
		return
	default:
		err = cmdInstall(args)
	}
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gift-kiosk-installer:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `usage:
  sudo kiosk-installer [-repo URL -dir DIR] [-no-reboot] PACKAGE[@BRANCH] install
  sudo gift-kiosk-installer update [-restart]
  gift-kiosk-installer status
  sudo gift-kiosk-installer repair
  sudo gift-kiosk-installer uninstall [-keep]

Installs a gift program from its repository as the kiosk of the device and
brings it up to date at every start. See
https://pkg.go.dev/github.com/worldiety/gift/cmd/kiosk-installer
`)
}

// parseArgs parses flags wherever they stand between the positional
// arguments, which it returns.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return pos, nil
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// mergeEnv returns base with the variables of add, which replace those of
// the same name.
func mergeEnv(base, add []string) []string {
	out := make([]string, 0, len(base)+len(add))
	names := map[string]bool{}
	for _, kv := range add {
		k, _, _ := strings.Cut(kv, "=")
		names[k] = true
	}
	for _, kv := range base {
		if k, _, _ := strings.Cut(kv, "="); !names[k] {
			out = append(out, kv)
		}
	}
	return append(out, add...)
}
