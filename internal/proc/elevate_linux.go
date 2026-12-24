package proc

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

/*
Elevate re-execs this program under sudo when it is not already root.

ptrace_scope=1 means a non-root process cannot open another process's
/proc/<pid>/mem, so anything that touches game memory has to run as root. This
replaces the current process, so it never returns when elevation happens.

Plain `sudo`, not `sudo -E`. Keeping the environment needs a SETENV tag on any
rule narrower than ALL, which the README's rule did not have -- so the rule it
recommended refused every run -- and SETENV hands a root process an environment
its caller chose. Nothing as root needs the caller's environment: the one thing
it was kept for, HOME, is now the invoking user's home from the password
database (internal/paths). A NOPASSWD rule naming this program makes it
seamless (spec 053).

The GUI never calls this. It runs unprivileged by design and reaches memory only
by shelling out to this program, which elevates on its own -- putting root
inside a process with a window in it is the thing that architecture exists to
avoid.
*/
func Elevate() error {
	if euid() == 0 {
		return nil
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find this executable: %w", err)
	}
	sudo, err := exec.LookPath("sudo")
	if err != nil {
		return fmt.Errorf("find sudo: %w", err)
	}
	//nolint:gosec // sudo is resolved through PATH and re-runs this same binary
	if err := syscall.Exec(sudo, elevateArgv(self, os.Args[1:]), os.Environ()); err != nil {
		return fmt.Errorf("re-run under sudo: %w", err)
	}
	return nil
}

/*
elevateArgv is the argv Elevate hands sudo: this program by its real path, then
its own arguments.

The real path, because that is what os.Executable gives on Linux, and it is the
path a sudo rule has to name: a rule naming the ~/.local/bin link an installer
makes does not match it (measured, spec 053).
*/
func elevateArgv(self string, args []string) []string {
	return append([]string{"sudo", self}, args...)
}
