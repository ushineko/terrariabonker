package proc

import (
	"testing"

	"github.com/stretchr/testify/require"
)

/*
The CLI re-runs itself as `sudo <its real path> <its arguments>`, and nothing
else.

No -E above all: a sudo rule narrower than ALL refuses -E unless it carries
SETENV, so with it the README's rule refused every run -- measured on sudo
1.9.17, "sorry, you are not allowed to preserve the environment" (spec 053).
*/
func TestElevationIsPlainSudoOnThisProgram(t *testing.T) {
	got := elevateArgv("/usr/bin/terrariabonker", []string{"set-hp", "max"})
	require.Equal(t, []string{"sudo", "/usr/bin/terrariabonker", "set-hp", "max"}, got)
	require.NotContains(t, got, "-E")
}
