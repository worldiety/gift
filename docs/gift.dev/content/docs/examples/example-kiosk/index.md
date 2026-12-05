---
title: Kiosk
weight: 8
---

This example is a gift program as the operating system of its device, built on package
[`kiosk`](https://pkg.go.dev/github.com/worldiety/gift/kiosk) and laid out like an iPad: a counter of finished
workpieces for a workbench. Its home screen shows the count of the shift, the shift and the machine on a
wallpaper; the dock opens the counter, the history of the shifts and the settings of the device; the status bar
shows the time, the count and the network.

{{< gallery-shot alt="The home screen of a simulated Raspberry Pi called Werkbank: the status bar with the time, the date, the count 37 of 120, Ethernet and Wi-Fi; a large glass card with the count and its buttons, two smaller cards with the shift and the machine, and at the bottom a glass dock with the icons Counter, History and Settings" >}}

Pulled down from the status bar, or tapped, it opens Control Center over a darkened screen: Wi-Fi, Ethernet, the
dark appearance, Settings, the brightness, and two controls of the workbench. On a 5 inch panel the frame is
smaller, the icons of the dock have no names, and the settings take the layout of an iPhone.

{{< gallery-shot prefix="compact" alt="Control Center on a 5 inch panel held upright: the time, Wi-Fi joined to Werkstatt and Ethernet connected, the dark appearance, Settings, a brightness slider, and the controls Machine and New Shift, over the darkened home screen" >}}

## Run it

From a checkout of the [repository](https://github.com/worldiety/gift):

```bash
go run ./cmd/example-kiosk -simulate                                 # a simulated Raspberry Pi, on any machine
go run ./cmd/example-kiosk -simulate -compact -width 360 -height 640 # as on a 5 inch panel, upright
go run ./cmd/example-kiosk -simulate -pin 2580                       # with a passcode set by the program
go run ./cmd/example-kiosk -simulate -lang de                        # in German
go run ./cmd/example-kiosk                                           # the system it runs on
```

With `-simulate` the settings show a Raspberry Pi 5 that only pretends: networks to join, updates to install and a
startup to switch, with nothing changed on your machine. Without it they show the system the program runs on:
macOS read only, and the desktop of Raspberry Pi OS or Ubuntu without root.

On a Raspberry Pi with Go, the kiosk installer makes it the kiosk of the device from the repository, with the
`install.yml` and the backgrounds beside its main package, and brings it up to date at every start, as
[Installation and updates](../../concepts/kiosks/#installation-and-updates) describes:

```bash
sudo go run github.com/worldiety/gift/cmd/kiosk-installer@latest github.com/worldiety/gift/cmd/example-kiosk install
```

`-compact` and `-regular` fix the layout; without them the width of the window decides, at 680 logical pixels.
`-width` and `-height` set the size of the window. The settings keep what is set in them, a passcode for instance,
in the directory `werkbank` of the user's configuration directory; **General → About** shows where.

## What to try

- Pull the status bar down for Control Center. Switch Wi-Fi off and on, or the dark appearance; tap a name to
  open its page of the settings. **Machine** pauses the machine on the home screen, **New Shift** starts a new
  shift, behind the passcode if one is set.
- Open **Counter** from the dock, count, and swipe the bar at its bottom up: the app shrinks with the finger and
  goes back into its icon, and the home screen shows the new count. Opened again, it is as it was.
- **Shop Floor** in Control Center shows the count large and dark for the shop floor, in guided access: nothing
  else can be reached. Control Center still comes down, with **New Shift** and **End Shop Floor**, both behind the
  passcode if one is set.
- Open **Settings** from the dock and tap a network in **Wi-Fi**. *Halle 2* asks for a password, and the simulation takes any of eight characters or
  more; *Gast* is open, and *Lager* is known and joins without one.
- Open the interface in **Ethernet** and set its IPv4 address to *Manual*, with an address, a subnet mask and a
  router, as in the network of a building's automation. *Apply* asks whether to keep the settings, and they come
  back by themselves after a minute unless you do.
- **General → Software Update** lists the packages of a simulated upgrade and installs them with their progress.
- **General → Startup** switches what the device starts into, the kiosk or the desktop.
- Set a passcode in **Passcode** and choose what it protects. **Counter** is the page of the program, whose
  stepper sets the goal of a shift. Four wrong attempts make it wait a minute.
- **Display** switches between the light and the dark appearance, as Control Center does.

## Code

{{< example-code >}}
