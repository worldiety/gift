package main

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/worldiety/gift/kiosk/system"
)

func TestAnInstallYMLIsRead(t *testing.T) {
	s, err := parseSpec([]byte(`
name: werkbank
packages:
  - cups
  - libturbojpeg0
build:
  tags: [kiosk, nofacecrop]
  ldflags: -s -w
  env:
    CGO_ENABLED: 1
args: [-lang, de]
env:
  WERKBANK_PRINTER: CZ01
orientation: landscape
session:
  - werkbank-displays
background:
  - img/background-16x9.jpg
  - ../shared/background-9x16.jpg
post_script:
  - install -m 0644 polkit/50-werkbank.rules /etc/polkit-1/rules.d/
  - |
    if ! lpstat -p CZ01; then
      lpadmin -p CZ01 -E
    fi
`))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.check("example.com/werkbank/cmd/app", "/src", "cmd/app"); err != nil {
		t.Fatal(err)
	}
	if s.Name != "werkbank" || !slices.Equal(s.Packages["apt"], []string{"cups", "libturbojpeg0"}) {
		t.Errorf("%+v", s)
	}
	if !slices.Equal(s.Build.Tags, []string{"kiosk", "nofacecrop"}) || s.Build.LDFlags != "-s -w" || s.Build.Env["CGO_ENABLED"] != "1" {
		t.Errorf("build %+v", s.Build)
	}
	if !slices.Equal(s.Args, []string{"-lang", "de"}) || s.Env["WERKBANK_PRINTER"] != "CZ01" {
		t.Errorf("args %v, env %v", s.Args, s.Env)
	}
	want := []string{"/src/cmd/app/img/background-16x9.jpg", "/src/cmd/shared/background-9x16.jpg"}
	if got := s.backgrounds("/src", "cmd/app"); !slices.Equal(got, want) {
		t.Errorf("backgrounds %v, want %v", got, want)
	}
	if s.orientation() != system.Landscape {
		t.Errorf("orientation %q", s.Orientation)
	}
	if !slices.Equal(s.Session, []string{"werkbank-displays"}) {
		t.Errorf("session %q", s.Session)
	}
	if len(s.PostScript) != 2 || !strings.HasPrefix(s.PostScript[1], "if ! lpstat") {
		t.Errorf("post_script %q", s.PostScript)
	}
}

func TestPackagesAndScriptsHaveTwoForms(t *testing.T) {
	s, err := parseSpec([]byte("packages:\n  apt: [cups]\n  dnf: [cups-client]\npost_script: echo one\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Packages["apt"], []string{"cups"}) || !slices.Equal(s.Packages["dnf"], []string{"cups-client"}) {
		t.Errorf("%v", s.Packages)
	}
	if !slices.Equal(s.PostScript, Script{"echo one"}) {
		t.Errorf("%q", s.PostScript)
	}
}

func TestWithoutAnInstallYMLTheProgramIsNamedAfterItsDirectory(t *testing.T) {
	s, err := parseSpec(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.check("example.com/app/cmd/gift-app", "/src", "cmd/gift-app"); err != nil || s.Name != "gift-app" {
		t.Fatalf("%q, %v", s.Name, err)
	}
}

func TestMistakesInAnInstallYMLAreFound(t *testing.T) {
	for _, c := range []struct{ yml, want string }{
		{"pakages: [cups]\n", "field pakages not found"},
		{"name: Werk bank\n", "name"},
		{"env:\n  1X: y\n", "not the name of a variable"},
		{"background: [/etc/passwd]\n", "must be relative"},
		{"background: [../../../etc/passwd]\n", "outside the repository"},
		{"packages: [--force-yes]\n", "not a package"},
		{"orientation: sideways\n", "neither landscape nor portrait"},
		{"args: {a: b}\n", "cannot unmarshal"},
	} {
		s, err := parseSpec([]byte(c.yml))
		if err == nil {
			err = s.check("example.com/app/cmd/app", "/src", "cmd/app")
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.yml, err, c.want)
		}
	}
}

// The post_script runs in one shell, shows each command and stops at the
// first that fails.
func TestThePostScriptStopsAtTheFirstFailure(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	s := Script{"X=it\\'s", "echo \"$X\"", "false", "echo never"}
	out, err := exec.Command(bash, "-c", s.shell()).CombinedOutput()
	if err == nil {
		t.Fatal("the script did not fail")
	}
	got := string(out)
	for _, want := range []string{"$ X=it\\'s\n", "$ echo \"$X\"\nit's\n", "$ false\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the output lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "never") {
		t.Errorf("the script ran on:\n%s", got)
	}
}

func TestARepositoryIsFoundForAPackage(t *testing.T) {
	r, err := resolve(context.Background(), "github.com/owner/app/cmd/gift-app")
	if err != nil || r.url != "https://github.com/owner/app.git" || r.dir != "cmd/gift-app" {
		t.Fatalf("%+v, %v", r, err)
	}
	page := `<html><head>
<meta name="go-source" content="example.com/x _ _ _">
<meta content="example.com/kiosk git https://git.example.com/team/kiosk.git" name="go-import">
</head></html>`
	r, err = repositoryOf("example.com/kiosk/cmd/app", page)
	if err != nil || r.url != "https://git.example.com/team/kiosk.git" || r.dir != "cmd/app" {
		t.Fatalf("%+v, %v", r, err)
	}
	if r, err := repositoryOf("example.com/kiosk", page); err != nil || r.dir != "" {
		t.Fatalf("the root: %+v, %v", r, err)
	}
	if _, err := repositoryOf("example.com/kiosky", page); err == nil {
		t.Fatal("a prefix of a name was taken for the repository")
	}
	if _, err := repositoryOf("example.com/kiosk", `<meta name="go-import" content="example.com/kiosk hg https://x">`); err == nil {
		t.Fatal("a Mercurial repository was taken")
	}
	for _, bad := range []string{"", "app", "github.com/owner/../x", "github.com/o/a b"} {
		if err := checkPackage(bad); err == nil {
			t.Errorf("%q was taken for a package", bad)
		}
	}
	if pkg, branch := splitRef("github.com/o/a/cmd/app@stable"); pkg != "github.com/o/a/cmd/app" || branch != "stable" {
		t.Errorf("%s, %s", pkg, branch)
	}
}

func TestTheConfigurationIsWrittenAndReadBack(t *testing.T) {
	c := Config{Package: "github.com/o/a/cmd/app", Repository: "https://github.com/o/a.git", Directory: "cmd/app", Branch: "main"}
	b, err := c.render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), marker+"\n") || !strings.Contains(string(b), "branch: main\n") {
		t.Fatalf("%s", b)
	}
	if u := renderUnit(); !strings.Contains(u, "ExecStart="+selfPath+" update\n") || !strings.Contains(u, "Type=oneshot") || strings.Contains(u, "Before=") {
		t.Fatalf("%s", u)
	}
	if filepath.Dir(statePath) != varDir {
		t.Fatal(statePath)
	}
}

func TestFlagsMayFollowTheArguments(t *testing.T) {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	noReboot := fs.Bool("no-reboot", false, "")
	repo := fs.String("repo", "", "")
	pos, err := parseArgs(fs, []string{"github.com/o/a/cmd/app", "install", "-no-reboot", "-repo", "/srv/a.git"})
	if err != nil || !slices.Equal(pos, []string{"github.com/o/a/cmd/app", "install"}) || !*noReboot || *repo != "/srv/a.git" {
		t.Fatalf("%v %v %v %q", pos, err, *noReboot, *repo)
	}
	env := mergeEnv([]string{"PATH=/bin", "HOME=/root"}, []string{"PATH=/usr/bin", "X=1"})
	if !slices.Equal(env, []string{"HOME=/root", "PATH=/usr/bin", "X=1"}) {
		t.Fatal(env)
	}
}

// The install.yml of the kiosk example is valid and its pictures are there.
func TestTheInstallYMLOfTheKioskExample(t *testing.T) {
	b, err := os.ReadFile("../example-kiosk/install.yml")
	if err != nil {
		t.Fatal(err)
	}
	s, err := parseSpec(b)
	if err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.Abs("../..")
	if err := s.check("github.com/worldiety/gift/cmd/example-kiosk", root, "cmd/example-kiosk"); err != nil {
		t.Fatal(err)
	}
	bgs := s.backgrounds(root, "cmd/example-kiosk")
	if s.Name != "example-kiosk" || len(bgs) != 3 {
		t.Fatalf("%+v", s)
	}
	for _, p := range bgs {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}

// The settings of a device in /etc/default/<name>, as a shell would read
// them.
func TestTheSettingsOfADeviceAreRead(t *testing.T) {
	got := parseEnvFile([]byte(`# Settings of this box
EVENTPRINT_PRINTER=CZ01
export EVENTPRINT_RELAY_TOKEN="a b=c"
EVENTPRINT_ROTATE='left'
  NO_SSL = true
not a line
1BAD=x
`))
	want := map[string]string{"EVENTPRINT_PRINTER": "CZ01", "EVENTPRINT_RELAY_TOKEN": "a b=c", "EVENTPRINT_ROTATE": "left", "NO_SSL": "true"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestVersionsAreComparedAsSemanticVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"v0.0.0-20261205131814-3fa9c376dfa2", "v0.0.0-20261205121719-c4e5bfdb30db", 1},
		{"v0.0.0-20261205121719-c4e5bfdb30db", "v0.0.0-20261205131814-3fa9c376dfa2", -1},
		{"v0.0.0-20261205121719-c4e5bfdb30db", "v0.0.0-20261205121719-c4e5bfdb30db", 0},
		{"v0.1.0", "v0.0.0-20261205131814-3fa9c376dfa2", 1},
		{"v0.1.1-0.20261210000000-abcdef012345", "v0.1.0", 1},
		{"v0.1.1-0.20261210000000-abcdef012345", "v0.1.1", -1},
		{"v1.10.0", "v1.9.3", 1},
		{"v1.0.0-rc.2", "v1.0.0-rc.10", -1},
		{"v1.0.0-alpha", "v1.0.0-alpha.1", -1},
		{"v2.0.0+incompatible", "v2.0.0", 0},
	} {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%s, %s) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// The version of the installer is gift's: the main module under go run,
// a dependency when it was built in the module of a program, and unknown
// from a checkout.
func TestTheVersionOfTheInstallerIsGifts(t *testing.T) {
	v := "v0.0.0-20261205131814-3fa9c376dfa2"
	run := &debug.BuildInfo{Main: debug.Module{Path: giftModule, Version: v}}
	inApp := &debug.BuildInfo{Main: debug.Module{Path: "github.com/o/app", Version: "(devel)"},
		Deps: []*debug.Module{{Path: "go.yaml.in/yaml/v3", Version: "v3.0.5"}, {Path: giftModule, Version: v}}}
	checkout := &debug.BuildInfo{Main: debug.Module{Path: giftModule, Version: "(devel)"}}
	replaced := &debug.BuildInfo{Main: debug.Module{Path: "github.com/o/app"},
		Deps: []*debug.Module{{Path: giftModule, Version: v, Replace: &debug.Module{Path: "../gift"}}}}
	for name, c := range map[string]struct {
		bi   *debug.BuildInfo
		want string
	}{"go run": {run, v}, "in the app": {inApp, v}, "checkout": {checkout, ""}, "replaced": {replaced, ""}} {
		if got := versionOf(c.bi); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// The hook of apt runs repair after every run of dpkg, is marked as the
// installer's own, and keeps apt working without the installer.
func TestAptHook(t *testing.T) {
	h := renderAptHook()
	if !strings.HasPrefix(h, marker) {
		t.Fatalf("the hook is not marked:\n%s", h)
	}
	want := `DPkg::Post-Invoke { "[ ! -x ` + selfPath + ` ] || ` + selfPath + ` repair || true"; };`
	if !strings.Contains(h, want) {
		t.Fatalf("the hook lacks %s:\n%s", want, h)
	}
}
