//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/worldiety/gift/kiosk/system"
)

// basePackages are what a kiosk of gift needs from apt: git and go for the
// source, the compositor labwc, Xwayland for Ebitengine's X11 window, wlr-randr
// to turn the screen, swaybg for the background and OpenGL through Mesa.
var basePackages = []string{
	"git", "ca-certificates", "golang-go",
	"labwc", "xwayland", "wlr-randr", "swaybg",
	"libgl1", "libegl1", "libgl1-mesa-dri",
}

// kioskMarker begins the files that package kiosk/system writes.
const kioskMarker = "# Written by the kiosk of gift"

func step(format string, a ...any) { fmt.Printf("==> "+format+"\n", a...) }
func note(format string, a ...any) { fmt.Printf("    "+format+"\n", a...) }

func cmdInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	repo := fs.String("repo", "", "the address of the repository to clone, instead of the one of the package")
	dir := fs.String("dir", "", "with -repo: the directory of the package in the repository")
	noReboot := fs.Bool("no-reboot", false, "do not restart the device at the end")
	fs.Usage = usage
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 || pos[1] != "install" {
		usage()
		return errors.New("expected PACKAGE[@BRANCH] install")
	}
	pkg, branch := splitRef(pos[0])
	if err := checkPackage(pkg); err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return errors.New("the installer changes the system; run it with sudo")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	unlock, err := lock()
	if err != nil {
		return err
	}
	defer unlock()

	p, err := detect()
	if err != nil {
		return err
	}
	sys := system.Open()
	step("installing %s on %s %s", pkg, sys.Platform().Name, sys.Platform().Version)
	r := repository{url: *repo, dir: *dir}
	if *repo == "" || *dir == "" {
		found, err := resolve(ctx, pkg)
		if err != nil {
			return err
		}
		r.url, r.dir = cmpOr(*repo, found.url), cmpOr(*dir, found.dir)
	}
	note("repository %s, directory %s", r.url, cmpOr(r.dir, "."))

	step("preparing the system")
	if err := p.install(ctx, basePackages); err != nil {
		return err
	}
	if err := copySelf(); err != nil {
		return err
	}
	if err := writeUnit(ctx); err != nil {
		return err
	}

	c := Config{Package: pkg, Repository: r.url, Directory: r.dir, Branch: branch}
	step("cloning %s", r.url)
	if err := clone(ctx, &c); err != nil {
		return err
	}
	b, err := c.render()
	if err != nil {
		return err
	}
	if err := writeAtomic(configPath, b, 0o644); err != nil {
		return err
	}
	rev, err := gitOut(ctx, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if up, err := upgradeSelf(ctx, c); err != nil {
		note("the installer stays as it is: %v", err)
	} else if up {
		return reexec()
	}
	prev, _ := loadState()
	if _, err := apply(ctx, sys, p, c, prev, rev, system.BootKiosk); err != nil {
		return err
	}
	if err := run(ctx, "", nil, "systemctl", "enable", "--quiet", unitName); err != nil {
		return err
	}
	if *noReboot {
		step("installed; the kiosk starts with the next start of the device")
		return nil
	}
	step("installed; restarting the device")
	return run(ctx, "", nil, "systemctl", "reboot")
}

func cmdUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	restart := fs.Bool("restart", false, "restart the kiosk when a new version was installed, for an update from a shell")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return errors.New("the update changes the system; run it with sudo")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	unlock, err := lock()
	if err != nil {
		return err
	}
	defer unlock()
	// A failed update leaves the installed program as it was and does not
	// fail the unit: the session's launcher starts the program either way.
	if err := update(ctx, *restart); err != nil {
		step("the update failed, the installed program stays: %v", err)
		st, _ := loadState()
		report(PhaseFailed, st.Name)
	}
	return nil
}

func update(ctx context.Context, restart bool) error {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	prev, _ := loadState()
	report(PhaseChecking, prev.Name)
	// First, and without the network: an upgrade of the system since the
	// last start may have taken the display manager or the splash.
	keep(ctx)
	p, err := detect()
	if err != nil {
		return err
	}
	sys := system.Open()
	if err := writeUnit(ctx); err != nil {
		return err
	}
	if _, err := os.Stat(srcDir + "/.git"); err != nil {
		step("cloning %s", c.Repository)
		if err := clone(ctx, &c); err != nil {
			return err
		}
	} else {
		if _, err := gitOut(ctx, "remote", "set-url", "origin", c.Repository); err != nil {
			return err
		}
		step("fetching %s of %s", c.Branch, c.Repository)
		fctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		_, err := gitOut(fctx, "fetch", "--quiet", "--prune", "origin", "+refs/heads/"+c.Branch+":refs/remotes/origin/"+c.Branch)
		cancel()
		if err != nil {
			// Offline: build what was fetched last, if it was not built.
			note("cannot fetch: %v", err)
		}
	}
	rev, err := gitOut(ctx, "rev-parse", "--verify", "refs/remotes/origin/"+c.Branch+"^{commit}")
	if err != nil {
		return err
	}
	if rev == prev.Revision && prev.Name != "" && fileExists("/usr/local/bin/"+prev.Name) {
		step("up to date at %s", short(rev))
		return nil
	}
	step("updating from %s to %s", cmpOr(short(prev.Revision), "nothing"), short(rev))
	report(PhasePreparing, prev.Name)
	if _, err := gitOut(ctx, "reset", "--hard", "--quiet", rev); err != nil {
		return err
	}
	if _, err := gitOut(ctx, "clean", "-ffdxq"); err != nil {
		return err
	}
	// The program may require a newer gift than this installer is, one
	// that knows a part of install.yml this one does not.
	if up, err := upgradeSelf(ctx, c); err != nil {
		note("the installer stays as it is: %v", err)
	} else if up {
		return reexec()
	}
	// Somebody may have chosen the desktop in the settings of the kiosk;
	// an update keeps that.
	boot := system.BootKiosk
	if su, err := sys.Startup(ctx); err == nil && su.Installed && su.Boot == system.BootDesktop {
		boot = system.BootDesktop
	}
	st, err := apply(ctx, sys, p, c, prev, rev, boot)
	if err != nil {
		return err
	}
	switch {
	case prev.Name != "" && prev.Name != st.Name:
		// The running session belongs to the kiosk that is gone.
		step("the kiosk is now %s; restarting the device", st.Name)
		return run(ctx, "", nil, "systemctl", "--no-block", "reboot")
	case restart:
		step("restarting %s-kiosk.service", st.Name)
		return run(ctx, "", nil, "systemctl", "--no-block", "restart", st.Name+"-kiosk.service")
	}
	return nil
}

// apply installs the checked out revision: the packages of install.yml,
// the program, the post_script and the kiosk. It returns the new state.
func apply(ctx context.Context, sys system.System, p packager, c Config, prev State, rev string, boot system.Boot) (State, error) {
	appDir := filepath.Join(srcDir, c.Directory)
	raw, err := os.ReadFile(filepath.Join(appDir, specFile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return State{}, err
	}
	if raw == nil {
		note("%s has no %s; installing it as it is", c.Package, specFile)
	}
	spec, err := parseSpec(raw)
	if err != nil {
		if strings.Contains(err.Error(), "not found in type") {
			err = fmt.Errorf("%w; this installer is gift %s, which does not know that part: the program raises gift in its go.mod, or it is installed with kiosk-installer@<commit of gift>",
				err, cmpOr(installerVersion(), "built from a checkout"))
		}
		return State{}, err
	}
	if err := spec.check(c.Package, srcDir, c.Directory); err != nil {
		return State{}, err
	}
	if err := checkOwner(spec.Name); err != nil {
		return State{}, err
	}
	// The packages of the kiosk too, in case one was removed since.
	step("installing the packages of %s", specFile)
	report(PhasePackages, spec.Name)
	if err := p.install(ctx, slices.Concat(basePackages, spec.Packages[p.name()])); err != nil {
		return State{}, err
	}
	step("building %s at %s (minutes on a Raspberry Pi)", c.Package, short(rev))
	report(PhaseBuilding, spec.Name)
	program, err := build(ctx, c, spec)
	if err != nil {
		return State{}, err
	}
	if len(spec.PostScript) > 0 {
		step("running the post_script of %s", specFile)
		report(PhaseScript, spec.Name)
		env := mergeEnv(toolEnv(), []string{
			"GIFT_KIOSK_NAME=" + spec.Name,
			"GIFT_KIOSK_PROGRAM=" + program,
			"GIFT_KIOSK_SOURCE=" + srcDir,
		})
		if err := run(ctx, appDir, env, "/bin/bash", "-c", spec.PostScript.shell()); err != nil {
			return State{}, err
		}
	}
	if prev.Name != "" && prev.Name != spec.Name {
		step("removing the kiosk %s", prev.Name)
		removeKiosk(ctx, prev.Name)
	}
	step("installing %s as the kiosk", spec.Name)
	report(PhaseInstalling, spec.Name)
	err = sys.Install(ctx, system.Installation{
		Name:        spec.Name,
		Executable:  program,
		Launcher:    []string{selfPath, "launch"},
		Backgrounds: spec.backgrounds(srcDir, c.Directory),
		Orientation: spec.orientation(),
		Boot:        boot,
	})
	if err != nil {
		return State{}, err
	}
	st := State{
		Source: system.Source{Package: c.Package, Repository: c.Repository, Branch: c.Branch, Revision: rev, Installed: time.Now().UTC()},
		Name:   spec.Name, Args: spec.Args, Env: spec.Env, Session: spec.Session,
	}
	return st, st.save()
}

// build builds the program into buildDir and returns its path.
func build(ctx context.Context, c Config, s Spec) (string, error) {
	out := filepath.Join(buildDir, s.Name)
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return "", err
	}
	args := []string{"build", "-trimpath", "-o", out + ".new"}
	if len(s.Build.Tags) > 0 {
		args = append(args, "-tags", strings.Join(s.Build.Tags, ","))
	}
	if s.Build.LDFlags != "" {
		args = append(args, "-ldflags", s.Build.LDFlags)
	}
	args = append(args, ".")
	env := mergeEnv(toolEnv(), envList(s.Build.Env))
	if err := run(ctx, filepath.Join(srcDir, c.Directory), env, goPath, args...); err != nil {
		os.Remove(out + ".new")
		return "", err
	}
	return out, os.Rename(out+".new", out)
}

// toolEnv is the environment of go build and of the post_script: that of
// root, the same at the installation and at a start. go keeps its caches
// where it always does for root, those of sudo go run too.
func toolEnv() []string {
	return []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME=/root",
		"LANG=C.UTF-8",
		"DEBIAN_FRONTEND=noninteractive",
	}
}

// cmdLaunch is the session's launcher: it waits for the update of this
// start, then becomes the program, with the arguments and the environment
// of install.yml.
func cmdLaunch(args []string) error {
	if len(args) == 0 {
		return errors.New("launch needs the program")
	}
	program := args[0]
	name := filepath.Base(program)
	// The screen says what the update does, on the background; see
	// screen.go.
	scr := openScreen(name)
	// systemctl start waits for the update this start queued, joins it if
	// it runs and returns at once if it is done.
	fmt.Println("gift-kiosk-installer: waiting for the update")
	cmd := exec.Command("systemctl", "start", unitName)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	tick := time.NewTicker(500 * time.Millisecond)
wait:
	for {
		select {
		case err := <-done:
			if err != nil {
				fmt.Println("gift-kiosk-installer: the update:", err)
			}
			break wait
		case <-tick.C:
			if st, ok := readStatus(); ok {
				scr.show(st)
			}
		}
	}
	tick.Stop()
	if st, ok := readStatus(); ok && st.Phase == PhaseFailed {
		// Long enough to be read before the program covers it.
		scr.show(st)
		time.Sleep(4 * time.Second)
	}
	st, _ := loadState()
	for i := 0; !fileExists(program); i++ {
		if i == 0 {
			fmt.Printf("gift-kiosk-installer: %s is missing; waiting for it\n", program)
			scr.show(Status{Phase: PhaseWaiting, Name: name})
		}
		time.Sleep(10 * time.Second)
	}
	scr.show(Status{Phase: PhaseStarting, Name: name})
	scr.close()
	argv := slices.Concat(args, st.Args)
	env := mergeEnv(os.Environ(), envList(st.Env))
	if st.Name != "" {
		if b, err := os.ReadFile(deviceEnv(st.Name)); err == nil {
			env = mergeEnv(env, envList(parseEnvFile(b)))
		}
	}
	// The commands of the session are children of this thread, which goes
	// on as the program: when the program ends, the kernel ends them too,
	// and a restart of the session does not leave one behind.
	runtime.LockOSThread()
	for _, c := range st.Session {
		cmd := exec.Command("/bin/bash", "-c", c)
		cmd.Env = env
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
		if err := cmd.Start(); err != nil {
			fmt.Printf("gift-kiosk-installer: session: %s: %v\n", c, err)
		}
	}
	fmt.Printf("gift-kiosk-installer: starting %s\n", strings.Join(argv, " "))
	// The session runs in a scope of logind, so the journal files what it
	// writes under neither the unit nor the program; systemd-cat puts the
	// program's output, a panic say, under its name: journalctl -t <name>.
	if cat := "/usr/bin/systemd-cat"; fileExists(cat) {
		return syscall.Exec(cat, slices.Concat([]string{cat, "-t", filepath.Base(program)}, argv), env)
	}
	return syscall.Exec(program, argv, env)
}

func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	ctx := context.Background()
	c, err := loadConfig()
	if err != nil {
		return err
	}
	st, _ := loadState()
	fmt.Printf("package     %s@%s\n", c.Package, c.Branch)
	fmt.Printf("repository  %s (%s)\n", c.Repository, cmpOr(c.Directory, "."))
	v, _ := output(ctx, goPath, "env", "GOVERSION")
	fmt.Printf("go          %s (%s), with GOTOOLCHAIN=auto the version of go.mod\n", goPath, cmpOr(v, "missing"))
	fmt.Printf("installer   %s\n", cmpOr(installerVersion(), "built from a checkout"))
	if st.Name != "" {
		fmt.Printf("kiosk       %s, /usr/local/bin/%s\n", st.Name, st.Name)
		fmt.Printf("revision    %s, installed %s\n", st.Revision, st.Installed.Local().Format(time.DateTime))
	}
	for _, u := range []string{unitName, st.Name + "-kiosk.service"} {
		if u == "-kiosk.service" {
			continue
		}
		enabled, _ := output(ctx, "systemctl", "is-enabled", u)
		active, _ := output(ctx, "systemctl", "is-active", u)
		fmt.Printf("%-11s %s, %s\n", strings.TrimSuffix(u, ".service"), enabled, active)
	}
	return nil
}

func cmdUninstall(args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	keep := fs.Bool("keep", false, "keep the checkout and the caches of go")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return errors.New("uninstalling changes the system; run it with sudo")
	}
	ctx := context.Background()
	unlock, err := lock()
	if err != nil {
		return err
	}
	defer unlock()
	st, _ := loadState()
	if st.Name != "" {
		sys := system.Open()
		if su, err := sys.Startup(ctx); err == nil && su.Desktop {
			step("starting the desktop from the next start")
			if err := sys.SetBoot(ctx, system.BootDesktop, false); err != nil {
				note("%v", err)
			}
		}
		step("removing the kiosk %s", st.Name)
		removeKiosk(ctx, st.Name)
	}
	step("removing the installer")
	run(ctx, "", nil, "systemctl", "disable", "--quiet", unitName)
	os.Remove(unitPath)
	os.Remove(aptHook)
	os.RemoveAll(filepath.Dir(configPath))
	if !*keep {
		os.RemoveAll(varDir)
	}
	os.Remove(selfPath)
	run(ctx, "", nil, "systemctl", "daemon-reload")
	step("removed; the packages stay. Restart the device.")
	return nil
}

// cmdRepair takes back what the script of a package took from the kiosk;
// apt runs it after every run of dpkg, see renderAptHook. It takes no lock:
// the installer's own runs of apt call it while they hold it, and it only
// sets what it finds changed.
func cmdRepair(args []string) error {
	fs := flag.NewFlagSet("repair", flag.ContinueOnError)
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return errors.New("the repair changes the system; run it with sudo")
	}
	keep(context.Background())
	return nil
}

// keep runs system.KeepKiosk and says what it took back. A failure fails
// nothing: the kiosk runs as it is, and the next start tries again.
func keep(ctx context.Context) {
	kept, err := system.KeepKiosk(ctx)
	for _, k := range kept {
		step("took back %s", k)
	}
	if err != nil {
		note("the kiosk could not take back what an upgrade took: %v", err)
	}
}

// lock takes the lock of the installer, so that an update from a shell and
// the one of the start do not work on the checkout at the same time. It
// waits for the other one.
func lock() (unlock func(), err error) {
	f, err := os.OpenFile("/run/gift-kiosk-installer.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		step("waiting for another run of the installer")
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
			f.Close()
			return nil, err
		}
	}
	return func() { f.Close() }, nil
}

// upgradedEnv is set for an installer that a newer one started in its own
// place, so that it does not try again.
const upgradedEnv = "GIFT_KIOSK_INSTALLER_UPGRADED"

// upgradeSelf brings the installer up to the version of gift that the
// program requires in its go.mod, if that is newer than this one: it builds
// that installer in the module of the program, puts it at selfPath and
// reports true, and the caller then starts it in its own place. That is
// how a part of install.yml that a newer gift knows reaches devices that
// were installed before: the program raises gift. An installer built from
// a checkout is kept, and so is one when the build fails, without a
// network say; the next start tries again.
func upgradeSelf(ctx context.Context, c Config) (bool, error) {
	cur := installerVersion()
	if os.Getenv(upgradedEnv) != "" || cur == "" {
		return false, nil
	}
	appDir := filepath.Join(srcDir, c.Directory)
	cmd := exec.CommandContext(ctx, goPath, "list", "-m", "-f", "{{if .Replace}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}", giftModule)
	cmd.Dir, cmd.Env = appDir, toolEnv()
	out, err := cmd.Output()
	want := strings.TrimSpace(string(out))
	if err != nil || !strings.HasPrefix(want, "v") || compareVersions(want, cur) <= 0 {
		return false, nil
	}
	step("bringing the installer from %s to %s, which %s requires", cur, want, c.Package)
	bin := filepath.Join(buildDir, "gift-kiosk-installer.new")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return false, err
	}
	// -mod=mod: the go.sum of the program lacks what only the installer
	// needs. The checkout is reset before it is built anyway.
	env := mergeEnv(toolEnv(), []string{"GOFLAGS=-mod=mod"})
	if err := run(ctx, appDir, env, goPath, "build", "-trimpath", "-o", bin, giftModule+"/cmd/kiosk-installer"); err != nil {
		return false, err
	}
	defer os.Remove(bin)
	b, err := os.ReadFile(bin)
	if err != nil {
		return false, err
	}
	return true, writeAtomic(selfPath, b, 0o755)
}

// reexec starts the installer at selfPath in the place of this process,
// with the same arguments. The lock goes with the old process.
func reexec() error {
	env := mergeEnv(os.Environ(), []string{upgradedEnv + "=1"})
	return syscall.Exec(selfPath, append([]string{selfPath}, os.Args[1:]...), env)
}

// checkOwner refuses a name whose files belong to something else than a
// kiosk of gift, such as "ssh".
func checkOwner(name string) error {
	dir := "/etc/" + name
	if _, err := os.Stat(dir); err == nil && !written(dir+"/kiosk.conf") {
		return fmt.Errorf("%s belongs to something else; give the kiosk another name in %s", dir, specFile)
	}
	if _, err := os.Stat(dir); err != nil && fileExists("/usr/local/bin/"+name) {
		return fmt.Errorf("/usr/local/bin/%s belongs to something else; give the kiosk another name in %s", name, specFile)
	}
	return nil
}

// removeKiosk removes the files of a kiosk that package kiosk/system wrote,
// and nothing else.
func removeKiosk(ctx context.Context, name string) {
	unit := "/etc/systemd/system/" + name + "-kiosk.service"
	if written(unit) {
		run(ctx, "", nil, "systemctl", "disable", "--quiet", name+"-kiosk.service")
		os.Remove(unit)
	}
	dir := "/etc/" + name
	if !written(dir + "/kiosk.conf") {
		return
	}
	for _, f := range []string{"kiosk.conf", "labwc/rc.xml", "labwc/autostart", "labwc/environment"} {
		os.Remove(filepath.Join(dir, f))
	}
	os.RemoveAll(dir + "/backgrounds")
	os.Remove(dir + "/labwc")
	os.Remove(dir)
	os.Remove("/usr/local/bin/" + name)
	if written(system.TouchRulePath) {
		os.Remove(system.TouchRulePath)
	}
	if err := system.ResetBootLook(ctx); err != nil {
		note("the start of the device keeps the look of the kiosk: %v", err)
	}
}

// written reports whether the file was written by package kiosk/system.
func written(path string) bool {
	b, err := os.ReadFile(path)
	return err == nil && bytes.HasPrefix(b, []byte(kioskMarker))
}

// copySelf copies the running installer to selfPath, where the unit and the
// launcher run it. Under go run it is a temporary file.
func copySelf() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, _ = filepath.EvalSymlinks(exe); exe == selfPath {
		return nil
	}
	in, err := os.Open(exe)
	if err != nil {
		return err
	}
	defer in.Close()
	var b bytes.Buffer
	if _, err := io.Copy(&b, in); err != nil {
		return err
	}
	return writeAtomic(selfPath, b.Bytes(), 0o755)
}

// writeUnit writes the unit of the installer and its hook into apt, each if
// it changed.
func writeUnit(ctx context.Context) error {
	if b, err := os.ReadFile(aptHook); err != nil || string(b) != renderAptHook() {
		if err := writeAtomic(aptHook, []byte(renderAptHook()), 0o644); err != nil {
			return err
		}
	}
	if b, err := os.ReadFile(unitPath); err == nil && string(b) == renderUnit() {
		return nil
	}
	if err := writeAtomic(unitPath, []byte(renderUnit()), 0o644); err != nil {
		return err
	}
	return run(ctx, "", nil, "systemctl", "daemon-reload")
}

// clone clones the repository into srcDir, in place of what was there, and
// fills in the default branch if c has none.
func clone(ctx context.Context, c *Config) error {
	if err := os.RemoveAll(srcDir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(srcDir), 0o755); err != nil {
		return err
	}
	args := []string{"clone", "--quiet"}
	if c.Branch != "" {
		args = append(args, "--branch", c.Branch)
	}
	if err := run(ctx, "", gitEnv(), "git", append(args, "--", c.Repository, srcDir)...); err != nil {
		return err
	}
	if c.Branch == "" {
		b, err := gitOut(ctx, "symbolic-ref", "--short", "HEAD")
		if err != nil {
			return err
		}
		c.Branch = b
	}
	return nil
}

// gitEnv is the environment of git: that of root, so that its settings
// and credentials for the repository count under systemd too, which sets
// no HOME, and never a prompt.
func gitEnv() []string {
	return mergeEnv(toolEnv(), []string{"GIT_TERMINAL_PROMPT=0", "LC_ALL=C"})
}

// gitOut runs git in the checkout and returns its output.
func gitOut(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", srcDir}, args...)...)
	cmd.Env = gitEnv()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// run runs a command with its output on ours. A nil env is ours.
func run(ctx context.Context, dir string, env []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", filepath.Base(name), strings.Join(args, " "), err)
	}
	return nil
}

// output runs a command and returns its output, also when it fails.
func output(ctx context.Context, name string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// packager installs packages of the system.
type packager interface {
	name() string
	install(ctx context.Context, pkgs []string) error
}

// detect returns the package manager of the system.
func detect() (packager, error) {
	b, _ := os.ReadFile("/etc/os-release")
	osr := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			osr[k] = strings.Trim(v, `"'`)
		}
	}
	family := " " + osr["ID"] + " " + osr["ID_LIKE"] + " "
	if _, err := exec.LookPath("apt-get"); err == nil && (strings.Contains(family, " debian ") || strings.Contains(family, " ubuntu ")) {
		return &apt{}, nil
	}
	return nil, fmt.Errorf("the installer knows apt (Debian, Raspberry Pi OS, Ubuntu), not %s", cmpOr(osr["PRETTY_NAME"], "this system"))
}

// apt installs with apt-get what dpkg does not have yet.
type apt struct{ updated bool }

func (a *apt) name() string { return "apt" }

func (a *apt) install(ctx context.Context, pkgs []string) error {
	missing := a.missing(ctx, pkgs)
	if len(missing) == 0 {
		return nil
	}
	note("installing %s", strings.Join(missing, " "))
	env := mergeEnv(os.Environ(), []string{"DEBIAN_FRONTEND=noninteractive"})
	if !a.updated {
		if err := run(ctx, "", env, "apt-get", "-q", "-o", "DPkg::Lock::Timeout=300", "update"); err != nil {
			return err
		}
		a.updated = true
	}
	args := append([]string{"-y", "-q", "-o", "DPkg::Lock::Timeout=300", "install", "--no-install-recommends"}, missing...)
	return run(ctx, "", env, "apt-get", args...)
}

func (a *apt) missing(ctx context.Context, pkgs []string) []string {
	// dpkg-query names what it knows; an unknown package is on stderr and
	// missing here.
	out, _ := exec.CommandContext(ctx, "dpkg-query", append([]string{"-W", "-f", "${binary:Package} ${db:Status-Abbrev}\n", "--"}, pkgs...)...).Output()
	installed := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[1] == "ii" {
			name, _, _ := strings.Cut(f[0], ":")
			installed[name] = true
		}
	}
	var missing []string
	for _, p := range pkgs {
		if name, _, _ := strings.Cut(p, ":"); !installed[name] && !slices.Contains(missing, p) {
			missing = append(missing, p)
		}
	}
	return missing
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func short(rev string) string {
	if len(rev) > 12 {
		return rev[:12]
	}
	return rev
}

func cmpOr(s, or string) string {
	if s == "" {
		return or
	}
	return s
}
