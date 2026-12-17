package configcmd

import (
	"strings"
	"testing"
)

func TestOnboardingMessageGuidesToVulpineConfig(t *testing.T) {
	msg := OnboardingMessage()
	if !strings.Contains(msg, "vulpine config") {
		t.Errorf("OnboardingMessage() = %q, want to mention `vulpine config`", msg)
	}
	for _, banned := range []string{"ZHIPU", "glm-4.5-air"} {
		if strings.Contains(msg, banned) {
			t.Errorf("OnboardingMessage() = %q, must not assume vendor %q", msg, banned)
		}
	}
}
