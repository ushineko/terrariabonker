//go:build !windows

package paths

import (
	"errors"
	"path/filepath"
	"testing"
)

/*
asRootUnderSudo makes this process look like the CLI elevated by sudo: euid 0,
and a password database that knows one user, uid 1234, at home.

The real calls would need the test to be root under sudo, which a headless run
is not.
*/
func asRootUnderSudo(t *testing.T, root bool, home string) {
	t.Helper()
	oldEuid, oldLookup := euid, lookupHome
	t.Cleanup(func() { euid, lookupHome = oldEuid, oldLookup })
	euid = func() int {
		if root {
			return 0
		}
		return 1234
	}
	lookupHome = func(uid string) (string, error) {
		if uid == "1234" {
			return home, nil
		}
		return "", errors.New("unknown uid " + uid)
	}
}

/*
As root under sudo the files are the invoking user's, wherever HOME points.

This is the contract that lets the CLI elevate without `sudo -E`, and it is a
security one: HOME belongs to whoever ran sudo, so a root process that took its
state directory from HOME would write wherever they said (spec 053).
*/
func TestUnderSudoTheHomeIsTheInvokingUsersNotHOME(t *testing.T) {
	user := t.TempDir()
	asRootUnderSudo(t, true, user)
	t.Setenv("SUDO_UID", "1234")
	t.Setenv("HOME", filepath.Join(t.TempDir(), "chosen-by-the-caller"))

	got, ok := ConfigDir()
	if want := filepath.Join(user, ".config", "terrariabonker"); !ok || got != want {
		t.Errorf("ConfigDir = %q, %v; want %q", got, ok, want)
	}
	got, ok = CacheDir()
	if want := filepath.Join(user, ".cache", "terrariabonker"); !ok || got != want {
		t.Errorf("CacheDir = %q, %v; want %q", got, ok, want)
	}
}

// Without sudo in the picture HOME is the answer, as it always was: an
// unprivileged run (even one that inherited SUDO_UID), a real root shell, a
// SUDO_UID of root itself, and a SUDO_UID the password database does not know.
func TestOutsideSudoTheHomeIsHOME(t *testing.T) {
	cases := []struct {
		name    string
		root    bool
		sudoUID string
	}{
		{"unprivileged, SUDO_UID inherited", false, "1234"},
		{"a real root shell", true, ""},
		{"sudo from root", true, "0"},
		{"an unknown invoking user", true, "999"},
		{"a SUDO_UID that is not a number", true, "nobody"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			asRootUnderSudo(t, c.root, filepath.Join(t.TempDir(), "the-password-database-home"))
			t.Setenv("SUDO_UID", c.sudoUID)
			home := t.TempDir()
			t.Setenv("HOME", home)
			got, ok := ConfigDir()
			if want := filepath.Join(home, ".config", "terrariabonker"); !ok || got != want {
				t.Errorf("ConfigDir = %q, %v; want %q", got, ok, want)
			}
		})
	}
}
