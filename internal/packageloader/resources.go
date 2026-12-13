package packageloader

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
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
	for _, directory := range p.manifest.Skills {
		skills, err := root.OpenRoot(directory)
		if err != nil {
			return err
		}
		walkErr := fs.WalkDir(skills.FS(), ".", func(name string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !d.IsDir() || name == "." {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			resource := path.Join(name, "SKILL.md")
			info, err := skills.Stat(resource)
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			command, _, err := p.readSkill(root, path.Join(directory, resource), strings.ReplaceAll(name, "/", ":"))
			if err != nil {
				return err
			}
			p.skills = append(p.skills, command)
			return fs.SkipDir
		})
		closeErr := skills.Close()
		if walkErr != nil {
			return walkErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	for _, declaration := range p.manifest.Entries {
		entry := Entry{Info: agent.EntryInfo{ID: packageconfig.EntryID(p.info.Name, declaration.Name), Package: p.info.Name, Name: declaration.Name, Kind: agent.EntryKind(declaration.Kind)}, Options: declaration.Options}
		if declaration.Kind == "skill" {
			command, raw, err := p.readSkill(root, declaration.Path, entry.Info.ID)
			if err != nil {
				return err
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
			raw, err := packageconfig.ReadResource(root, declaration.Instructions, packageconfig.MaxManifestBytes)
			if err != nil {
				return err
			}
			entry.Instructions = string(raw)
		}
		p.entries = append(p.entries, entry)
	}
	return nil
}

/* readSkill preserves legacy frontmatter defaults and content without raw parsing changes. */
func (p *loadedPackage) readSkill(root *os.Root, resource, name string) (*slash.Command, []byte, error) {
	raw, err := packageconfig.ReadResource(root, resource, 1<<20)
	if err != nil {
		return nil, nil, err
	}
	frontmatter, body, warning := slash.ParseFrontmatter(raw)
	if warning != nil {
		p.warnings = append(p.warnings, fmt.Sprintf("%s: %v", resource, warning))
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
