package slash

import "slices"

/* WithFixedSkills attaches owned startup resources outside standalone discovery and refresh. */
func (r *Registry) WithFixedSkills(commands []*Command) *Registry {
	fixed := NewRegistry(r.WorkDir()).WithoutDiscovery()
	for _, command := range commands {
		if command == nil {
			continue
		}
		copy := *command
		copy.fixedSkill = true
		copy.Aliases = slices.Clone(command.Aliases)
		copy.Frontmatter.Aliases = slices.Clone(command.Frontmatter.Aliases)
		copy.Frontmatter.AllowedTools = slices.Clone(command.Frontmatter.AllowedTools)
		copy.Frontmatter.Paths = slices.Clone(command.Frontmatter.Paths)
		if command.Frontmatter.Hooks != nil {
			hooks := *command.Frontmatter.Hooks
			copy.Frontmatter.Hooks = &hooks
		}
		fixed.Register(&copy)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fixedSkills = fixed
	r.cache.Invalidate()
	return r
}

/* LookupUserPrompt enforces package visibility for typed names and aliases while preserving standalone dispatch. */
func (r *Registry) LookupUserPrompt(name string) (*Command, bool) {
	cmd, ok := r.Lookup(name)
	if !ok || cmd.Type != CommandPrompt || (cmd.fixedSkill && !cmd.IsUserInvocable()) {
		return nil, false
	}
	return cmd, true
}

/* effectiveCommandsLocked preserves legacy precedence; a same-scope standalone resource wins a tie. */
func (r *Registry) effectiveCommandsLocked() map[string]*Command {
	if r.fixedSkills == nil {
		return r.commands
	}
	commands := make(map[string]*Command, len(r.commands))
	for name, command := range r.commands {
		commands[name] = command
	}
	for _, command := range r.fixedSkills.All() {
		if current, exists := commands[command.Name]; !exists || command.Source > current.Source {
			commands[command.Name] = command
		}
	}
	return commands
}

/* CheckConditional activates standalone and fixed resources under their own refresh lifetimes. */
func (r *Registry) CheckConditional(filePath string) []string {
	candidates := r.checkConditionalLocal(filePath)
	r.mu.RLock()
	fixed, callback := r.fixedSkills, r.onActivate
	r.mu.RUnlock()
	if fixed != nil {
		candidates = append(candidates, fixed.checkConditionalLocal(filePath)...)
	}
	r.cache.Invalidate()
	var activated []string
	/* Both layers must settle before a model-visible notification names the winner. */
	for _, candidate := range candidates {
		if effective, _ := r.Lookup(candidate.Name); candidate == effective {
			activated = append(activated, candidate.Name)
			if callback != nil {
				callback(candidate)
			}
		}
	}
	return activated
}
