//go:build !(linux && sailfish)

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "example-sailfish: build with CGO_ENABLED=0 GOOS=linux -tags sailfish against the patched Ebitengine; see sailfish/scripts/build-headless-test.sh")
	os.Exit(2)
}
