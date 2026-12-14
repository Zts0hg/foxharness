package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/llmconfig"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* TestTUIScenarioMemoryKeepsTemplateOutOfUserPreferences checks both memory layers in one session. */
func TestTUIScenarioMemoryKeepsTemplateOutOfUserPreferences(t *testing.T) {
	ctx := context.Background()
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	const template = "Always start with DEMO_PREFIX. Explain $0."
	const expanded = "Always start with DEMO_PREFIX. Explain RPC."
	const direct = "Please remember that I prefer concise answers."
	installTUIScenarioFixture(t, home, work, "skill", "---\nallowed-tools: [read_file]\n---\n"+template)
	model := &targetTUIProvider{}
	config := foxConfig{WorkDir: work, Model: "fixture", MaxTurns: 4,
		ResolvedLLM: llmconfig.ResolvedConfig{Protocol: "openai", BaseURL: "https://example.test", Model: "fixture"}}
	startup, err := newTUIStartupWithProviderFactory(ctx, config, tui.Interactions{
		Permissions: denyPermissionPort{}, Questions: cancelQuestionPort{}, PlanReview: cancelPlanPort{},
	}, func(llmconfig.ResolvedConfig) (provider.LLMProvider, error) { return model, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	result, scenarioErr := startup.Application.(app.ScenarioApplication).InvokeScenario(ctx, app.ScenarioCommand{
		EntryID: "fixture:run", Arguments: json.RawMessage(`["RPC"]`),
	}, nil)
	_, directErr := startup.Application.Run(ctx, app.RunCommand{Prompt: direct}, nil)
	if err := startup.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if scenarioErr != nil || result.Status != "succeeded" || directErr != nil {
		t.Fatalf("scenario=%+v err=%v direct err=%v", result, scenarioErr, directErr)
	}

	calls := model.snapshot()
	for _, input := range []string{expanded, direct} {
		call := lastTUIObservationForPrompt(t, calls, input)
		if input == direct && !strings.Contains(call.messages[0].Content, "the current user request") {
			t.Error("the follow-up must require current user evidence before saving preferences from history")
		}
		var generated bool
		for _, msg := range call.messages {
			if msg.Role == schema.RoleSystem && strings.Contains(msg.Content, "This task was generated") {
				generated = true
			}
		}
		if generated != (input == expanded) {
			t.Errorf("generated task guidance=%v for %q", generated, input)
		}
	}
	var sawPreference bool
	for _, call := range calls {
		input := lastDirectUserMessage(call.messages)
		if !strings.HasPrefix(input, "Conversation to review:") {
			continue
		}
		if strings.Contains(input, "DEMO_PREFIX") {
			t.Errorf("scenario leaked into memory extraction: %s", input)
		}
		sawPreference = sawPreference || strings.Contains(input, direct)
	}
	if !sawPreference {
		t.Fatal("missing memory extraction for the direct user preference")
	}
}
