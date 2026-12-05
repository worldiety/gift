package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/worldiety/gift/kiosk/system"
	"go.yaml.in/yaml/v3"
)

// specFile is the name of the file beside the main package of a program
// that says how to install it.
const specFile = "install.yml"

// Spec is the install.yml of a program. Every part is optional.
type Spec struct {
	// Name names the kiosk: the program is /usr/local/bin/<name> and its
	// unit <name>-kiosk.service. The default is the name of the directory
	// of the package, as go build names the program.
	Name string `yaml:"name"`
	// Packages are installed before the program is built, by package
	// manager; a plain list is for apt.
	Packages Packages `yaml:"packages"`
	// Build adjusts go build.
	Build Build `yaml:"build"`
	// Args and Env are the arguments and the environment of the program.
	Args []string          `yaml:"args"`
	Env  map[string]string `yaml:"env"`
	// Orientation is the shape the screen starts in, landscape or portrait:
	// a panel built the other way, as the Touch Displays of the Raspberry Pi
	// are built upright, is turned at the installation. Settings → Display
	// turns it later. Empty leaves it as it is built.
	Orientation string `yaml:"orientation"`
	// Session are shell commands that run in the session of the kiosk
	// beside the program, as root and with its environment: a loop that
	// mirrors the panel onto a television, say. They start before the
	// program and end with it.
	Session []string `yaml:"session"`
	// Background are pictures, relative to the directory of install.yml,
	// shown behind the program from the start of the session. Each screen
	// gets the one closest to its shape and size.
	Background []string `yaml:"background"`
	// PostScript is run by bash as root in the directory of install.yml,
	// after the program is built, at the installation and after every
	// update that builds a new revision. It must be repeatable. A list runs
	// in one shell, as in GitLab CI, and stops at the first command that
	// fails.
	PostScript Script `yaml:"post_script"`
}

// Build adjusts go build.
type Build struct {
	// Tags are the build tags.
	Tags []string `yaml:"tags"`
	// LDFlags are the flags of the linker, as -ldflags takes them.
	LDFlags string `yaml:"ldflags"`
	// Env is added to the environment of go build, CGO_ENABLED say.
	Env map[string]string `yaml:"env"`
}

// Packages are packages of the system by package manager, such as apt.
type Packages map[string][]string

// UnmarshalYAML reads a map by package manager, or a plain list for apt.
func (p *Packages) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		var list []string
		if err := n.Decode(&list); err != nil {
			return err
		}
		*p = Packages{"apt": list}
		return nil
	}
	var m map[string][]string
	if err := n.Decode(&m); err != nil {
		return err
	}
	*p = m
	return nil
}

// Script is a list of shell commands, or one block of them.
type Script []string

// UnmarshalYAML reads a list of commands or one block.
func (s *Script) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*s = Script{n.Value}
		return nil
	}
	var list []string
	if err := n.Decode(&list); err != nil {
		return err
	}
	*s = list
	return nil
}

// shell is the script for bash: each command is echoed before it runs, as
// GitLab CI does, so that the log shows where it stopped.
func (s Script) shell() string {
	var b strings.Builder
	b.WriteString("set -eo pipefail\n")
	for _, c := range s {
		if strings.TrimSpace(c) == "" {
			continue
		}
		fmt.Fprintf(&b, "printf '$ %%s\\n' %s\n%s\n", shellQuote(c), c)
	}
	return b.String()
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// parseSpec reads an install.yml. Unknown keys are errors, so that a typo
// does not pass in silence. Empty is the zero Spec.
func parseSpec(b []byte) (Spec, error) {
	var s Spec
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&s); err != nil && !errors.Is(err, io.EOF) {
		return Spec{}, fmt.Errorf("%s: %w", specFile, err)
	}
	return s, nil
}

// check validates the spec of the package in dir, a directory of the
// checkout root, and fills in the name.
func (s *Spec) check(pkg, root, dir string) error {
	if s.Name == "" {
		s.Name = path.Base(pkg)
	}
	if err := system.CheckName(s.Name); err != nil {
		return fmt.Errorf("%s: name: %w", specFile, err)
	}
	for k := range s.Env {
		if !envName.MatchString(k) {
			return fmt.Errorf("%s: env: %q is not the name of a variable", specFile, k)
		}
	}
	for k := range s.Build.Env {
		if !envName.MatchString(k) {
			return fmt.Errorf("%s: build: env: %q is not the name of a variable", specFile, k)
		}
	}
	switch s.Orientation {
	case "", "landscape", "portrait":
	default:
		return fmt.Errorf("%s: orientation: %q is neither landscape nor portrait", specFile, s.Orientation)
	}
	for _, c := range s.Session {
		if strings.TrimSpace(c) == "" {
			return fmt.Errorf("%s: session: an empty command", specFile)
		}
	}
	for _, b := range s.Background {
		if _, err := s.inside(root, dir, b); err != nil {
			return err
		}
	}
	for mgr, list := range s.Packages {
		for _, p := range list {
			if p == "" || strings.HasPrefix(p, "-") || strings.ContainsAny(p, " \t\n") {
				return fmt.Errorf("%s: packages: %s: %q is not a package", specFile, mgr, p)
			}
		}
	}
	return nil
}

// backgrounds returns the paths of the pictures in the checkout.
func (s *Spec) backgrounds(root, dir string) []string {
	var out []string
	for _, b := range s.Background {
		if p, err := s.inside(root, dir, b); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// inside resolves a path of install.yml, which must stay in the checkout.
func (s *Spec) inside(root, dir, p string) (string, error) {
	if p == "" || filepath.IsAbs(p) {
		return "", fmt.Errorf("%s: background: %q must be relative to the directory of %s", specFile, p, specFile)
	}
	full := filepath.Join(root, dir, filepath.FromSlash(p))
	rel, err := filepath.Rel(root, full)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("%s: background: %q is outside the repository", specFile, p)
	}
	return full, nil
}

// envList returns m as KEY=value, sorted.
func envList(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	slices.Sort(out)
	return out
}

// shellQuote quotes s for a shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// parseEnvFile reads the KEY=value lines of a file such as
// /etc/default/<name>: comments and empty lines are skipped, an export in
// front is allowed and quotes around the value are taken off.
func parseEnvFile(b []byte) map[string]string {
	env := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if !ok || !envName.MatchString(k) {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		env[k] = v
	}
	return env
}

// orientation is the Orientation of package kiosk/system.
func (s *Spec) orientation() system.Orientation {
	switch s.Orientation {
	case "landscape":
		return system.Landscape
	case "portrait":
		return system.Portrait
	}
	return system.AnyOrientation
}
