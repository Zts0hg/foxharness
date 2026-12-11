package slash

import "gopkg.in/yaml.v3"

/* PlanArguments prepares exact argument values without passing them through the raw parser. */
func (e *Executor) PlanArguments(command *Command, args []string, sessionID string) (ExecutionPlan, error) {
	return e.planArguments(command, args, sessionID, true)
}

/* copyPlanTools preserves explicit deny-all only for the additive structured path. */
func copyPlanTools(values []string, preserveEmpty bool) []string {
	if preserveEmpty && values != nil {
		return append([]string{}, values...)
	}
	return cloneAllowedTools(values)
}

/* cloneExecutionPlan owns mutable assessed metadata throughout prepared execution. */
func cloneExecutionPlan(plan ExecutionPlan) ExecutionPlan {
	plan.Commands = append([]string(nil), plan.Commands...)
	plan.AllowedTools = copyPlanTools(plan.AllowedTools, plan.preserveEmpty)
	if plan.Hooks != nil {
		copy := *plan.Hooks
		plan.Hooks = &copy
	}
	variables := make(map[string]string, len(plan.variables))
	for key, value := range plan.variables {
		variables[key] = value
	}
	plan.variables = variables
	return plan
}

/*
ParseStructuredFrontmatter reuses legacy defaults and warnings while preserving
an explicitly empty allowed-tools array. Omitted/null values still inherit; raw
standalone skill parsing retains its historical empty-array behavior.
*/
func ParseStructuredFrontmatter(content []byte) (Frontmatter, string, error) {
	frontmatter, body, err := ParseFrontmatter(content)
	if err != nil {
		return frontmatter, body, err
	}
	block, _, ok := extractFrontmatterBlock(content)
	if !ok {
		return frontmatter, body, nil
	}
	var fields map[string]any
	if err := yaml.Unmarshal([]byte(block), &fields); err != nil {
		return frontmatter, body, err
	}
	if values, ok := fields["allowed-tools"].([]any); ok && len(values) == 0 {
		frontmatter.AllowedTools = []string{}
	}
	return frontmatter, body, nil
}
