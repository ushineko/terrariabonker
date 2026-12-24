package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

/*
fakeSudo puts a `sudo` first on PATH that succeeds only for exactly allowed,
the way a NOPASSWD rule naming one command does, and records what it was asked.
*/
func fakeSudo(t *testing.T, allowed string) (log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "asked")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n[ \"$*\" = '" + allowed + "' ]\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sudo"), []byte(script), 0o755)) //nolint:gosec // a test's own script
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// Every CLI run is `sudo -n <cli> ...`: non-interactive, and no -E, which a
// rule naming this program refuses without SETENV (spec 053).
func TestTheCLIRunsUnderPlainNonInteractiveSudo(t *testing.T) {
	prog, prefix := cliLauncher("/usr/bin/terrariabonker")
	require.Equal(t, "sudo", prog)
	require.Equal(t, []string{"-n", "/usr/bin/terrariabonker"}, prefix)
}

/*
Passwordless sudo is judged by the CLI itself, not by `sudo -n true`.

A rule that allows only this program -- the README's -- once read as "sudo needs
a password", and the window ran without its worker on a machine set up exactly
as told.
*/
func TestARuleForTheCLIAloneIsPasswordlessSudo(t *testing.T) {
	cli := "/usr/bin/terrariabonker"
	log := fakeSudo(t, "-n "+cli+" --version")
	require.True(t, privilegeReady(cli))

	asked, err := os.ReadFile(log) //nolint:gosec // the test's own temp file
	require.NoError(t, err)
	require.Equal(t, "-n "+cli+" --version\n", string(asked), "the probe ran something other than the CLI")
}

// A sudo that refuses the CLI is not ready, and with no CLI there is nothing to
// ask about.
func TestASudoThatRefusesTheCLIIsNotReady(t *testing.T) {
	fakeSudo(t, "-n true")
	require.False(t, privilegeReady("/usr/bin/terrariabonker"))
	require.False(t, privilegeReady(""))
}
