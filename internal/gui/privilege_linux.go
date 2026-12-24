package gui

import (
	"context"
	"os/exec"
	"time"
)

/*
On Linux the CLI needs root to open the game's /proc/<pid>/mem, and the window
must never hold that privilege itself (see internal/proc). So every CLI run goes
through sudo, and the window first checks that sudo runs without a prompt.
*/

// cliLauncher returns the program to run and the argv before the subcommand.
// On Linux that is sudo with the CLI path.
//
// -n is non-interactive: without passwordless sudo the call fails at once with a
// clear message, where without it the process would block on a password prompt
// that has no terminal to appear on. No -E: a sudo rule narrower than ALL refuses
// it without SETENV, and the CLI as root needs nothing from this environment
// (spec 053).
func cliLauncher(cli string) (string, []string) {
	return "sudo", []string{"-n", cli}
}

/*
privilegeReady reports whether this CLI runs under sudo without a password, which
is what every memory operation here needs.

It asks about the CLI itself, launched exactly as every operation launches it,
and not about `sudo -n true`: a NOPASSWD rule that names only this program --
the one the README recommends -- does not cover `true`, and the window used to
report such a machine as having no passwordless sudo and leave its worker off.
`--version` touches nothing. Bounded, because this runs before the first section
is drawn and a sudo that hangs would hang the window's startup.
*/
func privilegeReady(cli string) bool {
	if cli == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), sudoProbeTimeout)
	defer cancel()
	prog, prefix := cliLauncher(cli)
	//nolint:gosec // explicit argv: sudo, -n, the CLI this window resolved, --version
	return exec.CommandContext(ctx, prog, append(prefix, "--version")...).Run() == nil
}

// sudoProbeTimeout bounds the passwordless-sudo check.
const sudoProbeTimeout = 5 * time.Second

// hideConsole does nothing on Linux: there is no console window to suppress.
func hideConsole(*exec.Cmd) {}
