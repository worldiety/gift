package main

import (
	"runtime/debug"
	"strconv"
	"strings"
)

// giftModule is the module the installer belongs to.
const giftModule = "github.com/worldiety/gift"

// installerVersion is the version of gift this installer was built from:
// the main module under go run …@version, a dependency when it was built in
// the module of a program. Empty when it is not known, for an installer
// built from a checkout, "(devel)".
func installerVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return versionOf(bi)
}

func versionOf(bi *debug.BuildInfo) string {
	v := ""
	if bi.Main.Path == giftModule {
		v = bi.Main.Version
	}
	for _, d := range bi.Deps {
		if d.Path == giftModule {
			if d.Replace != nil {
				return ""
			}
			v = d.Version
		}
	}
	if v == "(devel)" || !strings.HasPrefix(v, "v") {
		return ""
	}
	return v
}

// compareVersions compares two module versions as semantic versions, a
// pseudo-version such as v0.0.0-20261205131814-3fa9c376dfa2 included: -1 if
// a is older than b, 1 if newer, 0 if the same.
func compareVersions(a, b string) int {
	ac, ap := splitVersion(a)
	bc, bp := splitVersion(b)
	for i := range 3 {
		if c := compareNumbers(ac[i], bc[i]); c != 0 {
			return c
		}
	}
	switch {
	case ap == bp:
		return 0
	case ap == "":
		return 1 // a release is newer than its prereleases
	case bp == "":
		return -1
	}
	ai, bi := strings.Split(ap, "."), strings.Split(bp, ".")
	for i := 0; i < len(ai) && i < len(bi); i++ {
		an, aNum := numeric(ai[i])
		bn, bNum := numeric(bi[i])
		var c int
		switch {
		case aNum && bNum:
			c = compareNumbers(an, bn)
		case aNum:
			c = -1
		case bNum:
			c = 1
		default:
			c = strings.Compare(ai[i], bi[i])
		}
		if c != 0 {
			return c
		}
	}
	return compareNumbers(strconv.Itoa(len(ai)), strconv.Itoa(len(bi)))
}

// splitVersion splits v1.2.3-pre+build into its three numbers and the
// prerelease.
func splitVersion(v string) ([3]string, string) {
	v = strings.TrimPrefix(v, "v")
	v, _, _ = strings.Cut(v, "+")
	core, pre, _ := strings.Cut(v, "-")
	var n [3]string
	for i, p := range strings.SplitN(core, ".", 3) {
		n[i] = p
	}
	for i := range n {
		if n[i] == "" {
			n[i] = "0"
		}
	}
	return n, pre
}

func numeric(s string) (string, bool) {
	if s == "" {
		return s, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return s, false
		}
	}
	return s, true
}

// compareNumbers compares two decimal numbers of any length.
func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}
