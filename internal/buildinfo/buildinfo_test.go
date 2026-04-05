package buildinfo

import (
	"encoding/json"
	"testing"
)

func TestCurrentReturnsDefaults(t *testing.T) {
	reset := swapBuildInfo("dev", "unknown", "unknown")
	defer reset()

	info := Current()

	if info.Name != "go-im" {
		t.Fatalf("expected name go-im, got %q", info.Name)
	}
	if info.Version != "dev" {
		t.Fatalf("expected version dev, got %q", info.Version)
	}
	if info.Commit != "unknown" {
		t.Fatalf("expected commit unknown, got %q", info.Commit)
	}
	if info.BuiltAt != "unknown" {
		t.Fatalf("expected builtAt unknown, got %q", info.BuiltAt)
	}
}

func TestCurrentReflectsInjectedValues(t *testing.T) {
	reset := swapBuildInfo("1.2.3", "abc123", "2026-04-05T12:00:00Z")
	defer reset()

	info := Current()

	if info.Version != "1.2.3" {
		t.Fatalf("expected injected version, got %q", info.Version)
	}
	if info.Commit != "abc123" {
		t.Fatalf("expected injected commit, got %q", info.Commit)
	}
	if info.BuiltAt != "2026-04-05T12:00:00Z" {
		t.Fatalf("expected injected build date, got %q", info.BuiltAt)
	}
}

func TestCurrentSerializesToStableJSONShape(t *testing.T) {
	reset := swapBuildInfo("1.2.3", "abc123", "2026-04-05T12:00:00Z")
	defer reset()

	payload, err := json.Marshal(Current())
	if err != nil {
		t.Fatalf("marshal current info: %v", err)
	}

	expected := `{"name":"go-im","version":"1.2.3","commit":"abc123","builtAt":"2026-04-05T12:00:00Z"}`
	if string(payload) != expected {
		t.Fatalf("expected %s, got %s", expected, payload)
	}
}

func swapBuildInfo(version string, commit string, buildDate string) func() {
	prevVersion := Version
	prevCommit := Commit
	prevBuildDate := BuildDate

	Version = version
	Commit = commit
	BuildDate = buildDate

	return func() {
		Version = prevVersion
		Commit = prevCommit
		BuildDate = prevBuildDate
	}
}
