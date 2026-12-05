// Package host runs a gift application inside a native host on SailfishOS:
// a shared library that owns the window, the OpenGL ES context, the frame loop
// and the input method, and calls into the program through the C ABI of
// sailfish/shim/gift_host.h.
//
// The program is built against an Ebitengine patched with
// sailfish/ebiten-sailfish.patch (see sailfish/scripts/prepare-ebiten.sh),
// which lets Ebitengine's host driven mobile path build on Linux. It works in
// both layouts of gift_host.h, and one main package serves both:
//
//	func init() { host.Register(app.New, host.Options{}) } // layout C
//
//	func main() { // layout A
//		code, _ := host.Run(app.New, host.Options{})
//		os.Exit(code)
//	}
//
// Layout C, the Sailfish OS package: the program is a library the host's
// executable (the Qt launcher, /usr/bin/<app>) loads; it calls gift_app_init,
// which runs the application [Register] recorded. Needs cgo:
//
//	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -tags sailfish -buildmode=c-shared -o libgiftapp.so ./cmd/example-sailfish
//
// Layout A, tests and quick iteration: the program is the process, built
// without cgo; [Run] loads the host library with purego and hands it the main
// thread:
//
//	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags sailfish ./cmd/example-sailfish
//
// The package does nothing without the sailfish build tag on Linux.
package host
