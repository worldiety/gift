package kiosk

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// resetMark is the file in the data directory that asks the next start to
// empty it; see [ResetIfRequested].
const resetMark = ".factory-reset"

// ResetIfRequested empties dataDir when the settings reset the program to
// its factory settings before the last restart, and reports whether it
// did. A program that opens files in its data directory before [Run], as
// one that starts its services first does, calls it before that, with the
// directory of [Config.DataDir]; [New] calls it too.
//
// # Why twice
//
// The settings empty the directory when the reset is confirmed, leave this
// mark and restart the device. Between the two the program still runs, and
// it may write again, its state as it shuts down say: the mark makes the
// next start empty the directory once more, before anything has opened a
// file in it.
func ResetIfRequested(dataDir string) (bool, error) {
	if dataDir == "" {
		return false, nil
	}
	if _, err := os.Stat(filepath.Join(dataDir, resetMark)); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, emptyDir(dataDir)
}

// emptyDir removes everything in dir and keeps dir.
func emptyDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	var errs []error
	for _, e := range entries {
		errs = append(errs, os.RemoveAll(filepath.Join(dir, e.Name())))
	}
	return errors.Join(errs...)
}

// factoryReset empties the data directory of the program, leaves the mark
// of [ResetIfRequested] and restarts the device: the private directory of
// the program is gone with its settings, the passcode and what it stored,
// while what the system keeps, the networks it knows say, stays.
func (k *Kiosk) factoryReset(ctx context.Context) error {
	dir := k.cfg.DataDir
	if err := emptyDir(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, resetMark), nil, 0o600); err != nil {
		return err
	}
	return k.sys.Reboot(ctx)
}
