// Command onid is the Oni system. With no argument it is the control role,
// which the standalone supervisor starts with a lifeline; it starts itself in
// the Kura keeper role, runs first inside every shielded session, and
// removes its harness integrations when Ryoni is uninstalled.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"ryoku/oni/internal/browser"
	"ryoku/oni/internal/control"
	"ryoku/oni/internal/harness"
	"ryoku/oni/internal/kura/keeper"
	"ryoku/oni/internal/shield"
)

const usage = "usage: onid [retire | unwire | integrate <harness-id>... | harnesses | version | shield-exec -- <program> [arguments...]]"

func main() {
	os.Exit(run(os.Args[1:], os.Getenv("ONID_ROLE"), os.Stdout, os.Stderr))
}

// run picks the role from the arguments and ONID_ROLE and returns the exit
// status.
func run(args []string, role string, stdout, stderr io.Writer) int {
	if role == browser.BridgeRole {
		// Only onid starts the bridge, with the browser's pipe as fds 3 and
		// 4 in a namespace of its own; without those it refuses to run.
		return browser.BridgeMain(args)
	}
	if role != "" {
		if role != "kura" || len(args) != 0 {
			fmt.Fprintln(stderr, "onid: ONID_ROLE names no role this program has.")
			return 2
		}
		return keeper.Main(context.Background(), keeper.Options{})
	}
	if len(args) == 0 {
		if err := control.Main(); err != nil {
			fmt.Fprintln(stderr, "onid:", err)
			return 1
		}
		return 0
	}
	switch args[0] {
	case "shield-exec":
		return shield.ExecMain(args[1:])
	case "retire":
		if len(args) != 1 {
			break
		}
		if !localOnly(stderr) {
			return 1
		}
		if err := harness.DisconnectAll(); err != nil {
			fmt.Fprintln(stderr, "onid: could not remove every harness integration:", err)
			return 1
		}
		return 0
	case "unwire":
		if len(args) != 1 {
			break
		}
		if !localOnly(stderr) {
			return 1
		}
		if _, err := harness.UnwireAll(); err != nil {
			fmt.Fprintln(stderr, "onid: could not undo every harness's Gate settings:", err)
			return 1
		}
		return 0
	case "harnesses":
		if len(args) != 1 {
			break
		}
		list, err := harness.Harnesses()
		if err == nil {
			err = json.NewEncoder(stdout).Encode(list)
		}
		if err != nil {
			fmt.Fprintln(stderr, "onid:", err)
			return 1
		}
		return 0
	case "integrate":
		if len(args) < 2 {
			break
		}
		if !localOnly(stderr) {
			return 1
		}
		var errs []error
		for _, id := range args[1:] {
			if err := harness.Connect(id, harness.Deps{}); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", id, err))
			}
		}
		if err := errors.Join(errs...); err != nil {
			fmt.Fprintln(stderr, "onid:", err)
			return 1
		}
		return 0
	case "version":
		if len(args) != 1 {
			break
		}
		fmt.Fprintln(stdout, "onid", control.Version())
		return 0
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

// Offline integration changes are user operations, never harness tools.
func localOnly(stderr io.Writer) bool {
	if os.Getenv("ONI_SESSION") != "" {
		fmt.Fprintln(stderr, "onid: integration changes must run outside a harness session.")
		return false
	}
	return true
}
