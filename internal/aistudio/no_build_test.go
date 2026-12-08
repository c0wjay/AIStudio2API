package aistudio

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestParseModelsOmitsBuildVariants(t *testing.T) {
	// ListModels payload where code_assistant capability code 48 is enabled on gemini-4-neon.
	payload := `[[["models/gemini-4-neon",null,"1.0","Gemini 4 Neon","desc",1048576,65536,["generateContent","countTokens"],null,null,null,null,null,null,null,null,null,null,null,null,null,null,4,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,[1,25,48,52]]]]`
	models, err := ParseModels(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("ParseModels failed: %v", err)
	}
	if len(models) != 1 || models[0].ID != "gemini-4-neon" {
		t.Fatalf("expected only gemini-4-neon, got %#v", models)
	}
	for _, m := range models {
		if strings.HasSuffix(m.ID, assistantModelSuffix) || m.Capabilities["assistant_route"] {
			t.Fatalf("unexpected -build model synthesized: %+v", m)
		}
	}
}

func TestGenerateRejectsBuildModels(t *testing.T) {
	client := NewClient(ClientOptions{})
	_, err := client.Generate(context.Background(), GenerateRequest{
		Model: "gemini-4-neon-build",
	})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument for -build model, got %v", err)
	}
}

func TestGenerateRejectsBuildAndAssistantChannels(t *testing.T) {
	client := NewClient(ClientOptions{})
	for _, ch := range []Channel{ChannelBuild, ChannelAssistant} {
		lease := &AccountLease{account: &Account{ID: "test"}, channel: ch}
		ctx := ContextWithAccountLease(context.Background(), lease)
		_, err := client.Generate(ctx, GenerateRequest{
			Model: "gemini-4-neon",
		})
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("expected ErrInvalidArgument for channel %q, got %v", ch, err)
		}
	}
}
