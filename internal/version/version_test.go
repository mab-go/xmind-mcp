package version

import (
	"runtime/debug"
	"testing"
)

// TestFillFromBuildInfo checks the build info fills each variable the ldflags left at its
// default, and never one they set.
func TestFillFromBuildInfo(t *testing.T) {
	savedVersion, savedCommit, savedDate := Version, Commit, Date
	t.Cleanup(func() { Version, Commit, Date = savedVersion, savedCommit, savedDate })

	const sha = "50c31b58e7e6c0ffee0123456789abcdef012345"
	checkout := []debug.BuildSetting{
		{Key: "vcs", Value: "git"},
		{Key: "vcs.revision", Value: sha},
		{Key: "vcs.time", Value: "2026-10-22T22:54:31Z"},
		{Key: "vcs.modified", Value: "false"},
	}
	type vars struct{ version, commit, date string }
	unset := vars{unsetVersion, unsetCommit, unsetDate}
	ldflags := vars{"v0.2.0", "0123456789abcdef0123456789abcdef01234567", "2026-11-28"}

	for _, tc := range []struct {
		name     string
		start    vars
		main     string
		settings []debug.BuildSetting
		want     vars
	}{
		{"go install at a version", unset, "v0.2.0", nil, vars{"v0.2.0", unsetCommit, unsetDate}},
		{"go build in a checkout", unset, "v0.2.1-0.20261022225431-50c31b58e7e6", checkout,
			vars{"v0.2.1-0.20261022225431-50c31b58e7e6", sha, "2026-10-22"}},
		{"devel build with VCS info", unset, "(devel)", checkout, vars{unsetVersion, sha, "2026-10-22"}},
		{"devel build without VCS info, as go test", unset, "(devel)", nil, unset},
		{"no main module version", unset, "", nil, unset},
		{"empty VCS values", unset, "", []debug.BuildSetting{
			{Key: "vcs.revision", Value: ""}, {Key: "vcs.time", Value: ""},
		}, unset},
		{"ldflags set everything", ldflags, "v0.1.2", checkout, ldflags},
	} {
		t.Run(tc.name, func(t *testing.T) {
			Version, Commit, Date = tc.start.version, tc.start.commit, tc.start.date
			fillFromBuildInfo(&debug.BuildInfo{Main: debug.Module{Version: tc.main}, Settings: tc.settings})
			if got := (vars{Version, Commit, Date}); got != tc.want {
				t.Errorf("after fillFromBuildInfo: %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestShortCommit checks ShortCommit cuts Commit to its first 12 characters and returns a
// shorter one whole.
func TestShortCommit(t *testing.T) {
	saved := Commit
	t.Cleanup(func() { Commit = saved })

	for _, tc := range []struct {
		name, commit, want string
	}{
		{"full SHA", "0123456789abcdef0123456789abcdef01234567", "0123456789ab"},
		{"12 characters", "0123456789ab", "0123456789ab"},
		{"shorter, as the Makefile's fallback", "unknown", "unknown"},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			Commit = tc.commit
			if got := ShortCommit(); got != tc.want {
				t.Errorf("ShortCommit() with Commit %q = %q, want %q", tc.commit, got, tc.want)
			}
		})
	}
}
