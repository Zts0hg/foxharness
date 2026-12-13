package packageloader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* Skills returns owned auxiliary resources without publishing additional public scenario entries. */
func (o *Owner) Skills() []*slash.Command {
	var skills []*slash.Command
	for _, item := range o.packages {
		if item.info.Status != agent.PackageEnabled {
			continue
		}
		for _, skill := range item.skills {
			skills = append(skills, cloneEntry(Entry{Skill: skill}).Skill)
		}
	}
	return skills
}

/* loadResources captures declared entries and auxiliary skills from leased content. */
func (p *loadedPackage) loadResources(root *os.Root) error {
	err := packageconfig.WalkSkills(root, p.manifest.Skills, func(resource, name string) error {
		command, _, err := p.readSkill(root, resource, name, false)
		if err != nil {
			return err
		}
		p.skills = append(p.skills, command)
		return nil
	})
	if err != nil {
		return err
	}
	for _, declaration := range p.manifest.Entries {
		entry := Entry{Info: agent.EntryInfo{ID: packageconfig.EntryID(p.info.Name, declaration.Name), Package: p.info.Name, Name: declaration.Name, Kind: agent.EntryKind(declaration.Kind)}, Options: declaration.Options}
		if declaration.Kind == "skill" {
			command, raw, err := p.readSkill(root, declaration.Path, entry.Info.ID, true)
			if err != nil {
				return fmt.Errorf("entry %q skill %q: %w", entry.Info.ID, declaration.Path, err)
			}
			entry.Skill = command
			entry.SkillBytes = raw
			entry.Info.Description = command.Description
			entry.Info.ArgumentsSchema = json.RawMessage(`{"type":"array","items":{"type":"string"}}`)
		} else {
			entry.Info.ArgumentsSchema = append(json.RawMessage(nil), declaration.ArgumentsSchema...)
		}
		var err error
		entry.Schema, err = packageconfig.CompileSchema(entry.Info.ArgumentsSchema)
		if err != nil {
			return err
		}
		if declaration.Instructions != "" {
			raw, err := packageconfig.ReadResource(root, declaration.Instructions, packageconfig.MaxResourceBytes)
			if err != nil {
				return err
			}
			entry.Instructions = string(raw)
		}
		p.entries = append(p.entries, entry)
	}
	return nil
}

/*
readSkill keeps the legacy fallback to defaults for auxiliary resources. Public
entries require the nonempty bytes and valid frontmatter used by the dispatcher.
*/
func (p *loadedPackage) readSkill(root *os.Root, resource, name string, public bool) (*slash.Command, []byte, error) {
	raw, err := packageconfig.ReadResource(root, resource, packageconfig.MaxResourceBytes)
	if err != nil {
		return nil, nil, err
	}
	if public && len(raw) == 0 {
		return nil, nil, fmt.Errorf("skill file is empty")
	}
	frontmatter, body, err := slash.ParseStructuredFrontmatter(raw)
	if public && err != nil {
		return nil, nil, err
	}
	description := frontmatter.Description
	if description == "" {
		for _, line := range strings.Split(body, "\n") {
			if strings.TrimSpace(line) != "" {
				description = strings.TrimSpace(line)
				break
			}
		}
	}
	source := slash.SourceUser
	if p.info.Scope == agent.ScopeProject {
		source = slash.SourceProject
	}
	file := filepath.Join(root.Name(), filepath.FromSlash(resource))
	return &slash.Command{Type: slash.CommandPrompt, Name: name, Description: description, Aliases: append([]string(nil), frontmatter.Aliases...), Source: source, Frontmatter: frontmatter, Content: body, FilePath: file, SkillDir: filepath.Dir(file)}, raw, nil
}

/* cloneEntry copies mutable metadata while preserving immutable validator/process references. */
func cloneEntry(entry Entry) Entry {
	entry.Info.ArgumentsSchema = append(json.RawMessage(nil), entry.Info.ArgumentsSchema...)
	entry.SkillBytes = append([]byte(nil), entry.SkillBytes...)
	if entry.Options != nil {
		raw, _ := json.Marshal(entry.Options)
		entry.Options = new(agent.RunOptions)
		json.Unmarshal(raw, entry.Options)
	}
	if entry.Skill != nil {
		raw, _ := json.Marshal(entry.Skill.Frontmatter)
		command := *entry.Skill
		command.Frontmatter = slash.Frontmatter{}
		json.Unmarshal(raw, &command.Frontmatter)
		command.Aliases = append([]string(nil), entry.Skill.Aliases...)
		entry.Skill = &command
	}
	return entry
}
