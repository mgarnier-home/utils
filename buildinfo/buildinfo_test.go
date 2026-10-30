package buildinfo

import (
	"runtime/debug"
	"testing"
)

func withVars(t *testing.T, version, commit, date string) {
	t.Helper()
	oldVersion, oldCommit, oldDate := Version, Commit, Date
	Version, Commit, Date = version, commit, date
	t.Cleanup(func() { Version, Commit, Date = oldVersion, oldCommit, oldDate })
}

func vcsInfo(settings ...debug.BuildSetting) func() (*debug.BuildInfo, bool) {
	return func() (*debug.BuildInfo, bool) { return &debug.BuildInfo{Settings: settings}, true }
}

func TestGetPrefereLesValeursInjectees(t *testing.T) {
	withVars(t, "1.4.0", "abc123", "2026-10-30T10:00:00Z")

	got := get(vcsInfo(debug.BuildSetting{Key: "vcs.revision", Value: "def456"}))

	want := Info{Version: "1.4.0", Commit: "abc123", Date: "2026-10-30T10:00:00Z"}
	if got != want {
		t.Fatalf("get() = %+v, attendu %+v", got, want)
	}
}

func TestGetRetombeSurLesInfosVCS(t *testing.T) {
	withVars(t, "dev", "none", "unknown")

	got := get(vcsInfo(
		debug.BuildSetting{Key: "vcs.revision", Value: "def456"},
		debug.BuildSetting{Key: "vcs.time", Value: "2026-10-29T08:00:00Z"},
	))

	want := Info{Version: "dev", Commit: "def456", Date: "2026-10-29T08:00:00Z"}
	if got != want {
		t.Fatalf("get() = %+v, attendu %+v", got, want)
	}
}

func TestGetSansInfosDeBuild(t *testing.T) {
	withVars(t, "dev", "none", "unknown")

	for name, read := range map[string]func() (*debug.BuildInfo, bool){
		"ReadBuildInfo indisponible": func() (*debug.BuildInfo, bool) { return nil, false },
		"build hors dépôt git":       vcsInfo(),
	} {
		got := get(read)
		want := Info{Version: "dev", Commit: "none", Date: "unknown"}
		if got != want {
			t.Errorf("%s : get() = %+v, attendu %+v", name, got, want)
		}
	}
}
