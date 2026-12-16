package agenthost

import (
	"github.com/Zts0hg/foxharness/agent"
	"testing"
)

func TestExplicitChatGPTModel(t *testing.T) {
	t.Setenv("FOXHARNESS_LLM_API_KEY", "unrelated")
	home := t.TempDir()
	cfg := agent.Config{WorkDir: home, UserHome: home, DefaultModel: "plan", Models: []agent.ModelDefinition{{ID: "plan", Provider: agent.ProviderResponses, Auth: agent.AuthChatGPT, ChatGPTAccount: "one", Model: "gpt-new"}}}
	_, models, err := resolveConfig(cfg)
	if err != nil || models["plan"].UserHome != home || models["plan"].ChatGPTAccount != "one" || models["plan"].APIKey != "" {
		t.Fatal(models, err)
	}
	cfg.Models[0].APIKey = "bad"
	if _, _, err := resolveConfig(cfg); err == nil {
		t.Fatal("mixed credentials")
	}
}
