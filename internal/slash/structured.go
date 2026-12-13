package slash

/* PlanArguments prepares exact argument values without passing them through the raw parser. */
func (e *Executor) PlanArguments(command *Command, args []string, sessionID string) (ExecutionPlan, error) {
	return e.planArguments(command, args, sessionID, true)
}

/* copyPlanTools preserves explicit deny-all for public entries and fixed package skills. */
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
ParseStructuredFrontmatter preserves exact extension tool names and explicit
empty selections. Builtin aliases and omitted/null selections retain their
usual meaning.
*/
func ParseStructuredFrontmatter(content []byte) (Frontmatter, string, error) {
	return parseFrontmatter(content, true)
}
