package app

import "runtime/debug"

// commit is the full commit SHA, set by the image build with
// -ldflags "-X github.com/cendekia-app/platform/apps/backend/kernel/app.commit=...".
// A build inside the repository gets it from Go's own version stamp.
var commit string

// Commit returns the commit this binary was built from, or "unknown".
func Commit() string {
	if len(commit) == 40 {
		return commit
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) == 40 {
				return s.Value
			}
		}
	}
	return "unknown"
}

// BuildVersion names a build that has no release tag.
func BuildVersion() string { return devVersion(Commit()) }

// devVersion is dev- and the first 12 characters of the commit, or zeros when
// the commit is unknown.
func devVersion(commit string) string {
	if len(commit) != 40 {
		commit = "000000000000"
	}
	return "dev-" + commit[:12]
}
