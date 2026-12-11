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
	if cfg.BuildChatModels {
		t.Fatal("expected Default().BuildChatModels to be false")
	}
	cfg.UpstreamChannels = []string{"build"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Config.Validate to reject build channel")
	}
	cfg = Default()
	cfg.BuildChatModels = true
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "build") {
		t.Fatalf("expected Config.Validate to reject BUILD_CHAT_MODELS=true, got %v", err)
	}
	cfg = Default()
	cfg.BuildChatAccounts = "account-a"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "build") {
		t.Fatalf("expected Config.Validate to reject non-empty BUILD_CHAT_ACCOUNTS, got %v", err)
	}
}

func TestLoadRejectsBuildEnv(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
	}{
		{name: "upstream_channels", content: "UPSTREAM_CHANNELS=playground,build\n"},
		{name: "model_channels", content: "MODEL_CHANNELS=gemini-4-neon:build\n"},
		{name: "build_chat_models", content: "BUILD_CHAT_MODELS=true\n"},
		{name: "build_chat_accounts", content: "BUILD_CHAT_ACCOUNTS=account-a\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			envPath := filepath.Join(dir, ".env")
			if err := os.WriteFile(envPath, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(envPath); err == nil || !strings.Contains(err.Error(), "build") {
				t.Fatalf("expected Load to fail closed on %s, got %v", tc.name, err)
			}
		})
	}
}
