package system

import (
	"context"
	"errors"
	"math"
	"net/netip"
	"time"
)

// ErrReadOnly reports a change the system does not allow: the process does
// not run as root, or the platform is one gift only reads, such as macOS.
var ErrReadOnly = errors.New("system: read-only")

// ErrUnsupported reports something the system does not have, such as the
// brightness of an HDMI monitor or a release upgrade on Raspberry Pi OS.
var ErrUnsupported = errors.New("system: not supported")

// ErrWrongPassword reports that a wireless network rejected its password.
var ErrWrongPassword = errors.New("system: wrong password")

// System is the operating system of the device, as far as a settings app
// needs it. [Open] returns the one the program runs on, [Simulated] one that
// only pretends.
//
// Every method may block, on a D-Bus call, on a file or on a command, and is
// meant for a goroutine of its own; none of them touches the user interface.
// A method of something the system cannot do returns [ErrUnsupported] or
// [ErrReadOnly]; [System.Can] tells beforehand.
type System interface {
	// Platform describes the system.
	Platform() Platform
	// Can reports whether the system can do c.
	Can(c Capability) bool

	// Info describes the device and its operating system.
	Info(ctx context.Context) (Info, error)
	// SetHostname renames the device.
	SetHostname(ctx context.Context, name string) error

	// Storage reports the file systems and what takes their space.
	Storage(ctx context.Context) (Storage, error)
	// CleanTemporary deletes what the system can do without: downloaded
	// packages, old journal files, expired temporary files. It reports the
	// bytes it freed.
	CleanTemporary(ctx context.Context) (int64, error)

	// Interfaces lists the network interfaces, wired and wireless.
	Interfaces(ctx context.Context) ([]Interface, error)
	// SetWifi turns the wireless radio on or off.
	SetWifi(ctx context.Context, on bool) error
	// Scan searches for wireless networks with the device named device, and
	// lists each network once, by its strongest access point.
	Scan(ctx context.Context, device string) ([]AccessPoint, error)
	// Join connects device to a wireless network, remembering it.
	Join(ctx context.Context, device string, j Join) error
	// Forget deletes what the system remembers of a wireless network.
	Forget(ctx context.Context, ssid string) error
	// Configure sets the IPv4 configuration of the connection of device. The
	// change takes effect at once and is undone after the timeout of the
	// returned [Change] unless it is kept: a wrong address must not cut off
	// a device for good.
	Configure(ctx context.Context, device string, c IPConfig) (Change, error)

	// CheckUpdates refreshes the package lists and returns the packages
	// that an installation of kind would change.
	CheckUpdates(ctx context.Context, kind UpdateKind) ([]Package, error)
	// InstallUpdates installs the updates of kind, reporting its progress.
	InstallUpdates(ctx context.Context, kind UpdateKind, progress func(Progress)) error
	// Release reports whether a newer release of the operating system is
	// available, and whether it can be upgraded to in place.
	Release(ctx context.Context) (Release, error)
	// UpgradeRelease upgrades to the newer release.
	UpgradeRelease(ctx context.Context, progress func(Progress)) error

	// Reboot restarts the device, PowerOff shuts it down.
	Reboot(ctx context.Context) error
	PowerOff(ctx context.Context) error

	// Startup reports how the device starts.
	Startup(ctx context.Context) (Startup, error)
	// Install installs the program as the kiosk of the device; see
	// [Installation].
	Install(ctx context.Context, in Installation) error
	// SetBoot chooses what the device starts into the next time, and with
	// now set switches at once.
	SetBoot(ctx context.Context, b Boot, now bool) error

	// Display reports the screen.
	Display(ctx context.Context) (Display, error)
	// SetBrightness sets the backlight, from 0 to 1.
	SetBrightness(ctx context.Context, level float64) error
	// SetRotation turns the screen.
	SetRotation(ctx context.Context, r Rotation) error

	// Clock reports the time zone and the synchronisation of the clock.
	Clock(ctx context.Context) (Clock, error)
	// TimeZones lists the time zones the system knows, such as
	// "Europe/Berlin".
	TimeZones(ctx context.Context) ([]string, error)
	// SetTimeZone and SetNTP change them.
	SetTimeZone(ctx context.Context, zone string) error
	SetNTP(ctx context.Context, on bool) error
}

// Kind is the family of an operating system.
type Kind uint8

// The kinds of [Platform].
const (
	OtherKind Kind = iota
	RaspberryPiOS
	Ubuntu
	Debian
	MacOS
	SimulatedKind
)

// Platform describes the system a program runs on.
type Platform struct {
	Kind Kind
	// Name and Version are as the system names itself, such as "Raspberry
	// Pi OS" and "13 (trixie)".
	Name, Version string
	// Root reports whether the process may change the system.
	Root bool
}

// Capability is something a system may or may not be able to do.
type Capability uint16

// The capabilities of [System.Can].
const (
	CanHostname Capability = iota
	CanNetwork
	CanWifi
	CanUpdates
	CanReleaseUpgrade
	CanPower
	CanInstall
	CanBrightness
	CanRotation
	CanClock
	CanClean
)

// Info describes a device and its operating system.
type Info struct {
	Hostname string
	// OS is the full name of the operating system, such as "Debian
	// GNU/Linux 13 (trixie)", and Kernel the release of its kernel.
	OS, Kernel string
	// Model is the hardware, such as "Raspberry Pi 5 Model B Rev 1.0", and
	// Serial its serial number, if the system tells.
	Model, Serial string
	Arch          string
	// CPU names the processor, Cores counts its cores.
	CPU   string
	Cores int
	// Memory is the RAM in bytes, MemoryAvailable what is free for programs.
	Memory, MemoryAvailable uint64
	Uptime                  time.Duration
	// Temperature is the temperature of the processor in degrees Celsius,
	// or NaN if the system does not tell.
	Temperature float64
	// Undervoltage reports that the supply of a Raspberry Pi dropped below
	// its limit since it started, Throttled that it slowed down for that or
	// for the heat.
	Undervoltage, Throttled bool
	// RebootRequired reports that an update waits for a restart to take
	// effect.
	RebootRequired bool
}

// Storage is the file systems of a device and what takes their space.
type Storage struct {
	Volumes []Volume
	// Usage divides the space of the first volume into categories, such as
	// "System", "Temporary" and the data of the program.
	Usage []Usage
	// Cleanable is what [System.CleanTemporary] would free, about.
	Cleanable int64
}

// Volume is one mounted file system.
type Volume struct {
	Path, Device, Type string
	Total, Free        uint64
}

// Usage is the space one category takes.
type Usage struct {
	Name  string
	Bytes int64
}

// InterfaceKind is the kind of a network interface.
type InterfaceKind uint8

// The kinds of [Interface].
const (
	Ethernet InterfaceKind = iota + 1
	Wifi
)

// LinkState is the state of a network interface.
type LinkState uint8

// The states of [Interface].
const (
	Unavailable LinkState = iota
	Disconnected
	Connecting
	Connected
)

// Interface is a network interface and its connection.
type Interface struct {
	// Device is the name of the interface, such as "eth0" or "wlan0".
	Device string
	Kind   InterfaceKind
	MAC    string
	State  LinkState
	// Connection names the profile the interface is connected with, and
	// SSID the wireless network it is joined to.
	Connection string
	SSID       string
	// Signal is the strength of the wireless network, 0 to 100.
	Signal int
	// Enabled reports whether the radio of a wireless interface is on.
	Enabled bool
	// Addr is the address the interface has now, Config the configuration
	// it is set to.
	Addr   IPConfig
	Config IPConfig
}

// Method is how an interface gets its IPv4 address.
type Method uint8

// The methods of [IPConfig].
const (
	Automatic Method = iota
	Manual
)

// IPConfig is an IPv4 configuration. With [Automatic] the address, the
// router and, unless DNS is set, the name servers come from DHCP.
type IPConfig struct {
	Method  Method
	Address netip.Prefix
	Router  netip.Addr
	DNS     []netip.Addr
}

// AccessPoint is a wireless network in reach.
type AccessPoint struct {
	SSID string
	// Strength is the signal, 0 to 100.
	Strength int
	Secured  bool
	// Known reports that the system remembers the network, Active that the
	// interface is joined to it.
	Known, Active bool
}

// Join is what joining a wireless network takes.
type Join struct {
	SSID, Password string
	// Hidden is set for a network that does not announce itself.
	Hidden bool
	// Config is the IPv4 configuration of the new connection.
	Config IPConfig
}

// Change is a network configuration that is in effect but not yet kept.
type Change interface {
	// Timeout is how long after the change it is undone unless kept.
	Timeout() time.Duration
	// Keep makes the change permanent, Revert undoes it at once.
	Keep(ctx context.Context) error
	Revert(ctx context.Context) error
}

// Package is a package with a newer version.
type Package struct {
	Name, Current, Candidate string
	// Remove is set for a package a distribution upgrade removes; it has
	// no Candidate.
	Remove bool
}

// UpdateKind is which updates of the packages of the operating system
// [System.CheckUpdates] and [System.InstallUpdates] mean.
type UpdateKind uint8

const (
	// PackageUpdates are the newer versions of the installed packages, with
	// the new packages they need, never removing one: apt upgrade. What
	// would need more stays as it is, as a new kernel whose packages have
	// other names.
	PackageUpdates UpdateKind = iota
	// DistributionUpgrade also installs and removes what the changed
	// dependencies of the distribution ask for: apt dist-upgrade, which
	// Raspberry Pi calls full-upgrade and recommends to keep its system up
	// to date. It is not the upgrade to a new release; see
	// [System.UpgradeRelease].
	DistributionUpgrade
)

// Progress is how far an installation is.
type Progress struct {
	// Fraction is from 0 to 1, Status says what happens in the words of the
	// package manager, such as "Unpacking libc6".
	Fraction float64
	Status   string
	// Phase is what happens as a user interface says it in its language,
	// and Package the package it happens to, where the phase names one.
	Phase   Phase
	Package string
}

// Phase is the phase of an installation; see [Progress].
type Phase uint8

// The phases of [Progress].
const (
	// Working is a step the package manager names only in Status.
	Working Phase = iota
	// Downloading fetches the packages.
	Downloading
	// Installing unpacks and sets up Package.
	Installing
	// Finished is the end.
	Finished
)

// Release is the next release of the operating system.
type Release struct {
	// Available reports a newer release, named Name.
	Available bool
	Name      string
	// Supported reports that it can be upgraded to in place; Note says why
	// not, such as "Raspberry Pi OS is upgraded by installing a new image".
	Supported bool
	Note      string
}

// Boot is what a device starts into.
type Boot uint8

// The ways of [Startup].
const (
	// BootDesktop starts the desktop of the operating system.
	BootDesktop Boot = iota
	// BootKiosk starts the installed program full screen, as root.
	BootKiosk
)

// Startup is how a device starts.
type Startup struct {
	// Installed reports that the program is installed as the kiosk, as
	// Executable, and Boot what the device starts into.
	Installed  bool
	Executable string
	Boot       Boot
	// Desktop reports that the system has a desktop to boot into.
	Desktop bool
	// Kiosk reports that this process runs as the kiosk.
	Kiosk bool
	// Source is where cmd/kiosk-installer installed the program from, or
	// nil if it did not.
	Source *Source
}

// Source is where cmd/kiosk-installer, the way to install a program as the
// kiosk, installs it from, and what it installed last. It updates the
// program at every start of the device.
type Source struct {
	// Package is the main package, such as example.com/app/cmd/app, in
	// Repository; Branch is the branch it follows.
	Package    string `json:"package"`
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
	// Revision is the commit it built last, when it was Installed.
	Revision  string    `json:"revision"`
	Installed time.Time `json:"installed"`
}

// SourceFile is where cmd/kiosk-installer keeps the [Source] of what it
// installed, as JSON.
const SourceFile = "/var/lib/gift-kiosk-installer/state.json"

// InstallCommand is the command that installs the program of the main
// package pkg as the kiosk of a device.
func InstallCommand(pkg string) string {
	return "sudo go run github.com/worldiety/gift/cmd/kiosk-installer@latest " + pkg + " install"
}

// Installation describes the program to install as the kiosk.
type Installation struct {
	// Name identifies the kiosk in file and unit names, such as "fotobox".
	Name string
	// Executable is the program to copy; empty is the running one.
	Executable string
	// Args are passed to the program when the kiosk starts it.
	Args []string
	// Launcher, if set, is a command that the session runs in place of the
	// program, with the path of the program and Args appended. It starts
	// the program when it is ready to, after an update for example.
	Launcher []string
	// Backgrounds are pictures, JPEG or PNG, shown behind the program from
	// the start of the session: while it starts, while a Launcher waits and
	// whenever the program restarts. Each screen gets the one closest to its
	// shape and size. They are copied and replace those of an earlier
	// installation.
	Backgrounds []string
	// Orientation is the shape the screen starts in: a panel of the other
	// shape is turned at the installation, unless the settings turned it
	// already. The settings can turn it later.
	Orientation Orientation
	// Boot is what the device starts into from now on.
	Boot Boot
}

// Orientation is the shape a program wants its screen in.
type Orientation uint8

// The orientations of an [Installation].
const (
	// AnyOrientation leaves the screen as the panel is built.
	AnyOrientation Orientation = iota
	// Landscape turns a panel built upright, as the Touch Displays of the
	// Raspberry Pi are, by 270 degrees.
	Landscape
	// Portrait turns a panel built wide by 90 degrees.
	Portrait
)

// Rotation is the orientation of a screen, clockwise.
type Rotation uint16

// The rotations of [Display].
const (
	Rotate0   Rotation = 0
	Rotate90  Rotation = 90
	Rotate180 Rotation = 180
	Rotate270 Rotation = 270
)

// Display describes the screen.
type Display struct {
	// Output names the screen, such as "DSI-1".
	Output string
	// Width and Height are in pixels, as the screen is turned; WidthMM and
	// HeightMM its physical size, zero if unknown.
	Width, Height     int
	WidthMM, HeightMM int
	Rotation          Rotation
	// Brightness is from 0 to 1, valid if HasBrightness.
	Brightness    float64
	HasBrightness bool
}

// Diagonal is the size of the screen in inches, or 0 if unknown.
func (d Display) Diagonal() float64 {
	if d.WidthMM <= 0 || d.HeightMM <= 0 {
		return 0
	}
	w, h := float64(d.WidthMM), float64(d.HeightMM)
	return math.Sqrt(w*w+h*h) / 25.4
}

// PixelsPerInch is how fine the screen is, or 0 if its size is unknown.
func (d Display) PixelsPerInch() float64 {
	in := d.Diagonal()
	if in <= 0 || d.Width <= 0 || d.Height <= 0 {
		return 0
	}
	w, h := float64(d.Width), float64(d.Height)
	return math.Sqrt(w*w+h*h) / in
}

// Clock is the time zone of a device and the synchronisation of its clock.
type Clock struct {
	Zone string
	// NTP reports that the clock is synchronised from the network, and
	// Synchronized that it is now.
	NTP, Synchronized bool
}
