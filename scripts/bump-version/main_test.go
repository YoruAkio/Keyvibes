package main

import (
	"os"
	"strings"
	"testing"
)

func TestNextVersion(t *testing.T) {
	tests := []struct {
		current string
		bump    string
		want    string
	}{
		{"1.2.3", "patch", "1.2.4"},
		{"1.2.3", "minor", "1.3.0"},
		{"1.2.3", "major", "2.0.0"},
		{"1.2.3", "2.5.7", "2.5.7"},
	}
	for _, tt := range tests {
		got, err := nextVersion(tt.current, tt.bump)
		if err != nil {
			t.Fatalf("nextVersion(%q, %q): %v", tt.current, tt.bump, err)
		}
		if got != tt.want {
			t.Errorf("nextVersion(%q, %q) = %q, want %q", tt.current, tt.bump, got, tt.want)
		}
	}

	for _, bad := range []string{"1.2", "banana", "1.2.3.4"} {
		if _, err := nextVersion("1.2.3", bad); err == nil {
			t.Errorf("nextVersion(%q, %q) expected an error", "1.2.3", bad)
		}
	}
	if _, err := nextVersion("1.2", "patch"); err == nil {
		t.Error("invalid current version expected an error")
	}
}

func TestReplaceVersion(t *testing.T) {
	input := "{\n  \"name\": \"x\",\n  \"version\": \"1.2.3\",\n  \"nested\": {\"version\": \"9.9.9\"}\n}\n"
	want := "{\n  \"name\": \"x\",\n  \"version\": \"2.0.0\",\n  \"nested\": {\"version\": \"9.9.9\"}\n}\n"

	got, err := replaceVersion([]byte(input), "2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("replaceVersion:\n%s\nwant:\n%s", got, want)
	}

	if _, err := replaceVersion([]byte("{\n  \"name\": \"x\"\n}\n"), "2.0.0"); err == nil {
		t.Fatal("missing version field expected an error")
	}
}

func TestBumpChangelog(t *testing.T) {
	t.Chdir(t.TempDir())
	original := "# Changelog\n\n## [1.0.0] - 2024-01-01\n\n- first release\n"
	if err := os.WriteFile("CHANGELOG.md", []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	changed, err := bumpChangelog("1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("changelog was not updated")
	}
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "# Changelog\n\n## [1.1.0]") {
		t.Fatalf("release section was not inserted first:\n%s", data)
	}

	changed, err = bumpChangelog("1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("existing release section was duplicated")
	}
}
