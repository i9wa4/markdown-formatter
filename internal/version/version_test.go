package version

import (
	"runtime/debug"
	"testing"
)

func TestLine(t *testing.T) {
	const revision = "c53e35d1954a571d69920b2095eb448501d98c2c"
	tests := []struct {
		name     string
		version  string
		commit   string
		module   string
		revision string
		want     string
	}{
		{name: "linker tag wins", version: "v1.2.3", commit: "c53e35d", module: "v1.2.4", want: "mdfmt v1.2.3"},
		{name: "module tag", version: "dev", module: "v1.2.4", want: "mdfmt v1.2.4"},
		{name: "module prerelease tag", module: "v1.2.4-rc.1", want: "mdfmt v1.2.4-rc.1"},
		{name: "tag with timestamp-like prerelease", module: "v1.2.4-rc.0.0-20261227175700-c53e35d1954a", want: "mdfmt v1.2.4-rc.0.0-20261227175700-c53e35d1954a"},
		{name: "linker commit wins", version: "git-c53e35d", commit: revision, revision: "f06df8bddd37459be70019eb2786c2d801a689fc", want: "mdfmt dev (c53e35d)"},
		{name: "development VCS", version: "dev", commit: "unknown", module: "(devel)", revision: revision, want: "mdfmt dev (c53e35d)"},
		{name: "dirty tag", module: "v1.2.3+dirty", revision: revision, want: "mdfmt dev (c53e35d)"},
		{name: "pseudo-version with VCS", module: "v1.2.4-0.20261227175700-c53e35d1954a", revision: revision, want: "mdfmt dev (c53e35d)"},
		{name: "pseudo-version without VCS", module: "v0.0.0-20261227175700-c53e35d1954a", want: "mdfmt dev (unknown)"},
		{name: "prerelease pseudo-version", module: "v1.2.4-rc.1.0.20261227175700-c53e35d1954a", want: "mdfmt dev (unknown)"},
		{name: "invalid metadata", version: "v01.2.3", commit: "missing", module: "v1.2.4-01", revision: "c53e35d", want: "mdfmt dev (unknown)"},
		{name: "unavailable metadata", version: "dev", commit: "unknown", want: "mdfmt dev (unknown)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var info *debug.BuildInfo
			if tt.module != "" || tt.revision != "" {
				info = &debug.BuildInfo{
					Main:     debug.Module{Version: tt.module},
					Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: tt.revision}},
				}
			}
			if got := line(tt.version, tt.commit, info); got != tt.want {
				t.Fatalf("line() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestModulePseudoVersion(t *testing.T) {
	const (
		modulePath  = "github.com/i9wa4/markdown-formatter"
		sum         = "h1:C7RME0qxnVbG4MFyrsbdaiFl1iBOB6uf83kDYCtQX9c="
		pseudo      = "v0.1.5-0.20261228142606-6642e08f73b6"
		vcsRevision = "3b5cb985f3d16ddba5f0c31e16d13ca52122d318"
		unknown     = "mdfmt dev (unknown)"
	)
	tests := []struct {
		name string
		main debug.Module
		vcs  string
		want string
	}{
		{name: "verified Go install example", main: debug.Module{Path: modulePath, Version: pseudo, Sum: sum}, want: "mdfmt dev (6642e08)"},
		{name: "VCS wins", main: debug.Module{Path: modulePath, Version: pseudo, Sum: sum}, vcs: vcsRevision, want: "mdfmt dev (3b5cb98)"},
		{name: "tagged install", main: debug.Module{Path: modulePath, Version: "v0.1.4", Sum: sum}, want: "mdfmt v0.1.4"},
		{name: "predecessor prerelease", main: debug.Module{Path: modulePath, Version: "v0.1.5-rc.1.0.20261228142606-6642e08f73b6", Sum: sum}, want: "mdfmt dev (6642e08)"},
		{name: "no predecessor tag", main: debug.Module{Path: modulePath, Version: "v0.0.0-20261228142606-6642e08f73b6", Sum: sum}, want: "mdfmt dev (6642e08)"},
		{name: "missing module checksum", main: debug.Module{Path: modulePath, Version: pseudo}, want: unknown},
		{name: "uppercase Git suffix", main: debug.Module{Path: modulePath, Version: "v0.1.5-0.20261228142606-6642E08F73B6", Sum: sum}, want: unknown},
		{name: "invalid pseudo with VCS fallback", main: debug.Module{Path: modulePath, Version: "v0.1.5-0.20261228142606-6642E08F73B6", Sum: sum}, vcs: vcsRevision, want: "mdfmt dev (3b5cb98)"},
		{name: "ordinary prerelease", main: debug.Module{Path: modulePath, Version: "v0.1.5-rc.1", Sum: sum}, want: "mdfmt v0.1.5-rc.1"},
		{name: "noncanonical checksum padding bits", main: debug.Module{Path: modulePath, Version: pseudo, Sum: "h1:C7RME0qxnVbG4MFyrsbdaiFl1iBOB6uf83kDYCtQX9d="}, want: unknown},
		{name: "stable-derived pseudo-version with zero patch", main: debug.Module{Path: modulePath, Version: "v0.1.0-0.20261228142606-6642e08f73b6", Sum: sum}, want: unknown},
		{name: "invalid module checksum", main: debug.Module{Path: modulePath, Version: pseudo, Sum: "h1:invalid"}, want: unknown},
		{name: "different module", main: debug.Module{Path: "example.com/mdfmt", Version: pseudo, Sum: sum}, want: unknown},
		{name: "replaced module", main: debug.Module{Path: modulePath, Version: pseudo, Sum: sum, Replace: &debug.Module{Path: "."}}, want: unknown},
		{name: "dirty module", main: debug.Module{Path: modulePath, Version: pseudo + "+dirty", Sum: sum}, want: unknown},
		{name: "invalid timestamp", main: debug.Module{Path: modulePath, Version: "v0.1.5-0.20261328142606-6642e08f73b6", Sum: sum}, want: unknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := &debug.BuildInfo{
				Main:     tt.main,
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: tt.vcs}},
			}
			if got := line("dev", "unknown", info); got != tt.want {
				t.Fatalf("line() = %q, want %q", got, tt.want)
			}
		})
	}
}
