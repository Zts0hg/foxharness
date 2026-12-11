package scenarioexec

import (
	"fmt"
	"slices"

	"github.com/Zts0hg/foxharness/agent"
)

/* cloneOptions retains explicit empty selections and owns optional scalar pointers. */
func cloneOptions(options agent.RunOptions) agent.RunOptions {
	options.AllowedTools = slices.Clone(options.AllowedTools)
	if options.MaxTurns != nil {
		value := *options.MaxTurns
		options.MaxTurns = &value
	}
	if options.Timeout != nil {
		value := *options.Timeout
		options.Timeout = &value
	}
	return options
}

/* intersectTools applies every present restriction while preserving nil inheritance. */
func intersectTools(lists ...[]string) []string {
	var result []string
	for _, values := range lists {
		if values == nil {
			continue
		}
		if result == nil {
			result = slices.Clone(values)
			continue
		}
		selected := make([]string, 0, len(result))
		for _, value := range result {
			if slices.Contains(values, value) && !slices.Contains(selected, value) {
				selected = append(selected, value)
			}
		}
		result = selected
	}
	return result
}

/* effectiveOptions applies caller selections over defaults and intersects all tool restrictions. */
func effectiveOptions(host agent.RunOptions, entry *agent.RunOptions, caller agent.RunOptions, skillTools []string, skillEffort string) (agent.RunOptions, error) {
	result := cloneOptions(host)
	if skillEffort != "" {
		result.Effort = skillEffort
	}
	var entryTools []string
	if entry != nil {
		entryTools = entry.AllowedTools
	}
	for _, options := range []*agent.RunOptions{entry, &caller} {
		if options == nil {
			continue
		}
		if options.Model != "" {
			result.Model = options.Model
		}
		if options.Effort != "" {
			result.Effort = options.Effort
		}
		if options.MaxTurns != nil {
			if *options.MaxTurns <= 0 || host.MaxTurns != nil && *options.MaxTurns > *host.MaxTurns {
				return agent.RunOptions{}, fmt.Errorf("maxTurns must be positive and within the host ceiling")
			}
			value := *options.MaxTurns
			result.MaxTurns = &value
		}
		if options.Timeout != nil {
			if *options.Timeout <= 0 || host.Timeout != nil && *options.Timeout > *host.Timeout {
				return agent.RunOptions{}, fmt.Errorf("timeout must be positive and within the host ceiling")
			}
			value := *options.Timeout
			result.Timeout = &value
		}
	}
	result.AllowedTools = intersectTools(host.AllowedTools, entryTools, caller.AllowedTools, skillTools)
	return result, nil
}

/* narrowedStage permits only inherited model/effort and subsets of frozen tools and budgets. */
func narrowedStage(ceiling, request agent.RunOptions) (agent.RunOptions, error) {
	if request.Model != "" && request.Model != ceiling.Model {
		return agent.RunOptions{}, fmt.Errorf("stage cannot change the frozen model")
	}
	if request.Effort != "" && request.Effort != ceiling.Effort {
		return agent.RunOptions{}, fmt.Errorf("stage cannot change the frozen effort")
	}
	if ceiling.AllowedTools != nil {
		for _, name := range request.AllowedTools {
			if !slices.Contains(ceiling.AllowedTools, name) {
				return agent.RunOptions{}, fmt.Errorf("stage tool %q exceeds the frozen selection", name)
			}
		}
	}
	return effectiveOptions(ceiling, nil, request, nil, "")
}
