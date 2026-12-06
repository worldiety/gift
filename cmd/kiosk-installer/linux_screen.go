//go:build linux

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/worldiety/i18n"

	"github.com/worldiety/gift/kiosk/system"
)

// screen is the picture the launcher shows while it waits: the background
// of the kiosk with the phase of the update, drawn by swaybg over the
// session's own background. Each phase is a new picture and a new swaybg,
// started before the one of the phase before ends, so that the picture
// never blinks. Outside of a Wayland session, or without swaybg, it shows
// nothing.
type screen struct {
	name  string
	w, h  int
	base  image.Image
	texts *i18n.Bundle
	shown Status
	n     int
	proc  *os.Process
	file  string
}

func openScreen(name string) *screen {
	s := &screen{name: name}
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return s
	}
	if _, err := exec.LookPath("swaybg"); err != nil {
		return s
	}
	s.w, s.h = system.ScreenSize(name)
	if s.w <= 0 || s.h <= 0 {
		s.w, s.h = 1920, 1080
	}
	base, err := system.Background(name, s.w, s.h)
	if err != nil {
		base = system.DefaultBackground(s.w, s.h)
	}
	s.base, s.texts = base, texts(name)
	return s
}

// show shows st, unless it is shown.
func (s *screen) show(st Status) {
	if s.base == nil {
		return
	}
	if st.Name == "" {
		st.Name = s.name
	}
	if st.Phase == s.shown.Phase && st.Name == s.shown.Name {
		return
	}
	s.shown = st
	line, sub := phaseLines(st, s.texts)
	if line == "" {
		return
	}
	if err := os.MkdirAll(statusDir, 0o755); err != nil {
		return
	}
	path := filepath.Join(statusDir, fmt.Sprintf("screen-%d.png", s.n))
	s.n++
	f, err := os.Create(path)
	if err != nil {
		return
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	err = enc.Encode(f, statusPicture(s.base, s.w, s.h, line, sub))
	f.Close()
	if err != nil {
		os.Remove(path)
		return
	}
	cmd := exec.Command("swaybg", "-o", "*", "-i", path, "-m", "fill")
	if err := cmd.Start(); err != nil {
		os.Remove(path)
		return
	}
	go cmd.Wait()
	// The new picture is up before the old one goes.
	time.Sleep(400 * time.Millisecond)
	s.drop()
	s.proc, s.file = cmd.Process, path
}

// drop ends the swaybg of the picture shown and removes the picture.
func (s *screen) drop() {
	if s.proc != nil {
		s.proc.Kill()
		os.Remove(s.file)
		s.proc, s.file = nil, ""
	}
}

// close ends the picture shown a while after the program started, which
// takes the screen in front of it by then; a child of its own does that,
// as the launcher becomes the program.
func (s *screen) close() {
	if s.proc == nil {
		return
	}
	pid := strconv.Itoa(s.proc.Pid)
	k := exec.Command("/bin/sh", "-c", "sleep 20; kill "+pid+" 2>/dev/null; rm -f '"+s.file+"'")
	if k.Start() != nil {
		s.drop()
	}
}
