package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/i9wa4/markdown-formatter/internal/version"
)

func TestHelpAliases(t *testing.T) {
	for _, alias := range []string{"help", "--help", "-h"} {
		t.Run(alias, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if err := Run([]string{alias}, strings.NewReader(""), &stdout, &stderr); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Usage:", "  mdfmt version\n", "  mdfmt --version\n", "--write"} {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("stdout missing %q:\n%s", want, stdout.String())
				}
			}
			if stderr.Len() != 0 {
				t.Fatalf("unexpected stderr: %q", stderr.String())
			}
		})
	}
}

func TestVersionAliases(t *testing.T) {
	tests := []struct {
		name, version, commit, want string
	}{
		{name: "release", version: "v1.2.3", commit: "c53e35d", want: "mdfmt v1.2.3\n"},
		{name: "known dev", version: "git-c53e35d", commit: "c53e35d", want: "mdfmt dev (c53e35d)\n"},
		{name: "unknown dev", version: "dev", commit: "unknown", want: "mdfmt dev (unknown)\n"},
	}
	originalVersion, originalCommit := version.Version, version.Commit
	t.Cleanup(func() {
		version.Version, version.Commit = originalVersion, originalCommit
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version.Version, version.Commit = tt.version, tt.commit
			for _, alias := range []string{"version", "--version"} {
				t.Run(alias, func(t *testing.T) {
					var stdout, stderr bytes.Buffer
					if err := Run([]string{alias}, strings.NewReader(""), &stdout, &stderr); err != nil {
						t.Fatal(err)
					}
					if stdout.String() != tt.want || stderr.Len() != 0 {
						t.Fatalf("stdout = %q, want %q with empty stderr; stderr = %q", stdout.String(), tt.want, stderr.String())
					}
				})
			}
		})
	}
}

func TestFormatRemoveAndTableStdin(t *testing.T) {
	tests := []struct {
		args  []string
		input string
		want  string
	}{
		{args: nil, input: "## One\n### Two\n", want: "## 1. One\n\n### 1.1. Two\n"},
		{args: []string{"format"}, input: "## One\n### Two\n", want: "## 1. One\n\n### 1.1. Two\n"},
		{args: []string{"format", "--shift", "0"}, input: "# One\n", want: "# 1. One\n"},
		{args: []string{"--no-heading-numbering"}, input: "# One\nbody\n", want: "# One\n\nbody\n"},
		{args: []string{"remove-numbers"}, input: "## 1. One\n", want: "## One\n"},
		{args: []string{"remove"}, input: "## 1. One\n", want: "## One\n"},
		{args: []string{"table"}, input: "| A|B |\n|---|---|\n| x|yy|\n", want: "| A   | B   |\n| --- | --- |\n| x   | yy  |\n"},
		{args: []string{"spacing"}, input: "# One\nbody\n## Two\n", want: "# One\n\nbody\n\n## Two\n"},
	}
	for _, tc := range tests {
		var stdout, stderr bytes.Buffer
		if err := Run(tc.args, strings.NewReader(tc.input), &stdout, &stderr); err != nil {
			t.Fatalf("%v stderr=%s", err, stderr.String())
		}
		if stdout.String() != tc.want {
			t.Fatalf("want %q got %q", tc.want, stdout.String())
		}
	}
}

func TestDefaultFormatRunsAllPasses(t *testing.T) {
	input := "## One\nbody\n| 名前|Value |\n|---|---|\n| 日本|1|\n"
	want := "## 1. One\n\nbody\n| 名前 | Value |\n| ---- | ----- |\n| 日本 | 1     |\n"
	var stdout, stderr bytes.Buffer
	if err := Run(nil, strings.NewReader(input), &stdout, &stderr); err != nil {
		t.Fatalf("%v stderr=%s", err, stderr.String())
	}
	if stdout.String() != want {
		t.Fatalf("want %q got %q", want, stdout.String())
	}
}

func TestDefaultFormatNormalizesFinalNewline(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := Run(nil, strings.NewReader("## Final"), &stdout, &stderr); err != nil {
		t.Fatalf("%v stderr=%s", err, stderr.String())
	}
	if stdout.String() != "## 1. Final\n" {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}

func TestFileWriteMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doc.md")
	if err := os.WriteFile(path, []byte("## One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := Run([]string{"--write", path}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatalf("%v stderr=%s", err, stderr.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "## 1. One\n" {
		t.Fatalf("unexpected file content: %q", string(data))
	}
}

func TestInvalidShift(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := Run([]string{"format", "--shift", "-1"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "invalid shift") {
		t.Fatalf("expected invalid shift error, got %v", err)
	}
}
