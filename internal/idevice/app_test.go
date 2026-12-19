package idevice

import (
	"slices"
	"testing"
)

func TestTarget(t *testing.T) {
	for _, c := range []struct {
		remote, path string
		args         []string
	}{
		{"DCIM/a.mov", "/DCIM/a.mov", []string{"-u", "U"}},
		{AppPath("com.x", "/Documents/a.mov"), "/Documents/a.mov", []string{"-u", "U", "--documents", "com.x"}},
	} {
		args, p := target("U", c.remote)
		if p != c.path || !slices.Equal(args, c.args) {
			t.Errorf("target(%q) = %v %q", c.remote, args, p)
		}
	}
}
