//go:build !linux

package main

import "errors"

var errLinux = errors.New("the kiosk installer runs on Linux")

func cmdInstall([]string) error   { return errLinux }
func cmdUpdate([]string) error    { return errLinux }
func cmdLaunch([]string) error    { return errLinux }
func cmdStatus([]string) error    { return errLinux }
func cmdUninstall([]string) error { return errLinux }
func cmdRepair([]string) error    { return errLinux }
