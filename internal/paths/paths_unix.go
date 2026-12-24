//go:build !windows

package paths

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
)

func configDir() (string, bool) { return underHome(".config") }
func cacheDir() (string, bool)  { return underHome(".cache") }

func underHome(root string) (string, bool) {
	home, ok := homeDir()
	if !ok {
		return "", false
	}
	return filepath.Join(home, root, App), true
}

/*
The calls homeDir reaches the system through, named so a test can answer them:
the real ones would need the test to be root under sudo.
*/
var (
	euid       = os.Geteuid
	userHome   = os.UserHomeDir
	lookupHome = func(uid string) (string, error) {
		u, err := user.LookupId(uid)
		if err != nil {
			return "", fmt.Errorf("look up uid %s: %w", uid, err)
		}
		return u.HomeDir, nil
	}
)

/*
homeDir is the home of the person running this program, which under sudo is not
the one in HOME.

The CLI elevates with plain `sudo`, so as root its HOME is root's. The person
who ran it is in SUDO_UID, which sudo sets itself, and their home comes from the
password database. HOME is deliberately not consulted then: a root process
whose state directory the caller can choose is a root process the caller can
point at any directory, which is what made `sudo -E` (and the SETENV a sudo rule
needs for it) unsafe to recommend (spec 053).

Without SUDO_UID -- an unprivileged run, or a real root shell -- HOME is the
answer, as it always was. So is a SUDO_UID the password database does not know,
where root's own home is the safe fallback.
*/
func homeDir() (string, bool) {
	if euid() == 0 {
		if uid, err := strconv.Atoi(os.Getenv("SUDO_UID")); err == nil && uid != 0 {
			if home, err := lookupHome(strconv.Itoa(uid)); err == nil && home != "" {
				return home, true
			}
		}
	}
	home, err := userHome()
	if err != nil || home == "" {
		return "", false
	}
	return home, true
}
