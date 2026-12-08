package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildChannelRejected(t *testing.T) {
	if err := validateUpstreamChannels([]string{"playground"}); err != nil {
		t.Fatalf("expected playground to pass, got %v", err)
	}
	for _, bad := range [][]string{{"build"}, {"playground", "build"}, {}} {
		if err := validateUpstreamChannels(bad); err == nil {
			t.Fatalf("expected error for UPSTREAM_CHANNELS=%v", bad)
		}
	}
	if _, err := ParseModelChannels("gemini-4-neon:playground"); err != nil {
		t.Fatalf("expected playground channel mapping to pass, got %v", err)
	}
	if _, err := ParseModelChannels("gemini-4-neon:build"); err == nil || !strings.Contains(err.Error(), "build") {
		t.Fatalf("expected build channel error, got %v", err)
	}
	cfg := Default()
	cfg.UpstreamChannels = []string{"build"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Config.Validate to reject build channel")
	}
}

func TestLoadRejectsBuildEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("UPSTREAM_CHANNELS=playground,build\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(envPath); err == nil || !strings.Contains(err.Error(), "build") {
		t.Fatalf("expected Load to fail closed on build channel, got %v", err)
	}
}
