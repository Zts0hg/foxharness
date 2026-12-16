package main

import (
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/testsupport/entryfixture"

	"testing"
)

/* TestChatGPTSelection checks the real bench entry with a missing renewable grant. */
func TestChatGPTSelection(t *testing.T) {
	home := entryfixture.PlanHome(t)
	cfg, err := resolveBenchmarkLLMConfig(home, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := provider.NewProvider(cfg)
	if err != nil {
		t.Fatal(err)
	}
	entryfixture.CheckMissingPlan(t, p)

}
