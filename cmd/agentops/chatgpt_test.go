package main

import (
	"github.com/Zts0hg/foxharness/internal/testsupport/entryfixture"

	"testing"
)

/* TestChatGPTSelection checks the real agentops entry with a missing renewable grant. */
func TestChatGPTSelection(t *testing.T) {
	home := entryfixture.PlanHome(t)
	p, err := newConfiguredLLMProvider(home, nil)
	if err != nil {
		t.Fatal(err)
	}
	entryfixture.CheckMissingPlan(t, p)

}
