package configcmd

// OnboardingMessage returns the actionable guidance shown when vulpine starts
// with no configured LLM provider. It names `vulpine config` as the remediation step
// and deliberately avoids assuming any vendor or required environment variable.
func OnboardingMessage() string {
	return "No LLM provider is configured.\n\n" +
		"Run the setup wizard to add a provider in ~/.vulpine/settings.json.\n" +
		"    vulpine config\n\n" +
		"Then start vulpine again."
}
