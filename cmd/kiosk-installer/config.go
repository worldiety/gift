package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/worldiety/gift/kiosk/system"
	"go.yaml.in/yaml/v3"
)

// The files of the installer on the device.
const (
	selfPath   = "/usr/local/sbin/gift-kiosk-installer"
	unitName   = "gift-kiosk-installer.service"
	unitPath   = "/etc/systemd/system/" + unitName
	aptHook    = "/etc/apt/apt.conf.d/99gift-kiosk-installer"
	configPath = "/etc/gift-kiosk-installer/installer.yml"
	varDir     = "/var/lib/gift-kiosk-installer"
	srcDir     = varDir + "/src"   // the checkout
	buildDir   = varDir + "/build" // what go build wrote
	statePath  = system.SourceFile
)

// goPath is the go that builds the program: that of the distribution,
// package golang-go, which fetches the version go.mod asks for.
const goPath = "/usr/bin/go"

// marker begins every file the installer writes.
const marker = "# Written by gift-kiosk-installer (github.com/worldiety/gift/cmd/kiosk-installer)."

// Config is what the installer was told to install, in configPath. It may
// be changed by hand, to follow another branch say.
type Config struct {
	// Package is the main package of the program, such as
	// example.com/app/cmd/app.
	Package string `yaml:"package"`
	// Repository is the address git clones, and Directory the one of the
	// package in it.
	Repository string `yaml:"repository"`
	Directory  string `yaml:"directory"`
	// Branch is followed by every update.
	Branch string `yaml:"branch"`
}

func (c Config) render() ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(marker + "\n")
	b.WriteString("# The program the device updates and builds at every start. Change the\n")
	b.WriteString("# branch here to follow another one.\n")
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	if err := e.Encode(c); err != nil {
		return nil, err
	}
	return b.Bytes(), e.Close()
}

func loadConfig() (Config, error) {
	b, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("not installed: %w", err)
	}
	var c Config
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", configPath, err)
	}
	if c.Repository == "" || c.Branch == "" {
		return Config{}, fmt.Errorf("%s: repository and branch are needed", configPath)
	}
	return c, nil
}

// State is what the installer last installed, in statePath: the source
// that the settings of the kiosk show, and what the launcher needs.
type State struct {
	system.Source
	// Name is the name of the kiosk.
	Name string `json:"name"`
	// Args and Env are what the launcher starts the program with, and
	// Session what it starts beside it.
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Session []string          `json:"session,omitempty"`
}

// deviceEnv is the file of a device's own settings for the kiosk name: what
// belongs to this device and not into the repository, a token say. It is
// read at every start of the program and takes precedence over the env of
// install.yml.
func deviceEnv(name string) string { return "/etc/default/" + name }

func loadState() (State, error) {
	var s State
	b, err := os.ReadFile(statePath)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

func (s State) save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(statePath, append(b, '\n'), 0o644)
}

// renderUnit is the unit of the installer: it brings the program up to
// date at every start. The launcher of the kiosk's session waits for it,
// so the session shows the background meanwhile; it is not ordered before
// the kiosk, which would keep the screen dark.
func renderUnit() string {
	return marker + `
[Unit]
Description=Update of the kiosk program from its repository
Documentation=https://gift.dev/docs/concepts/kiosks/
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=` + selfPath + ` update
TimeoutStartSec=3600

[Install]
WantedBy=multi-user.target
`
}

// renderAptHook is the configuration of apt that runs repair after every
// run of dpkg: the package scripts are done by then. The test keeps apt
// working where the installer was removed by hand.
func renderAptHook() string {
	return marker + `
// After every run of dpkg the kiosk takes back what the script of a package
// took from it, such as display-manager.service or Plymouth's theme.
DPkg::Post-Invoke { "[ ! -x ` + selfPath + ` ] || ` + selfPath + ` repair || true"; };
`
}

// writeAtomic writes a file through a temporary one beside it.
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
