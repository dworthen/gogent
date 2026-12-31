package agent

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dworthen/gogent/internal/util"
)

//go:embed skills/*
var skillFiles embed.FS

type Skill struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	Path            string `json:"path"`
	ModelInvocation bool   `json:"model_invocation"` // false: person can still run it as /name but model does not see it ahead of time
}

func initSkillFiles(rootSkillsDir string) error {
	sub, err := fs.Sub(skillFiles, "skills")
	if err != nil {
		return err
	}

	err = util.CopyFS(sub, rootSkillsDir, false)
	if err != nil {
		return err
	}

	return nil
}

// frontMatter reads the `key: value` lines between two `---` lines that open a SKILL.md.
// A value may be quoted or folded. Nothing else of YAML is read
func frontMatter(text string) map[string]string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := map[string]string{}
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return out
	}
	key := ""
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			break
		}
		if key != "" && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			out[key] = strings.TrimSpace(out[key] + " " + strings.TrimSpace(line))
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(name) == "" || strings.HasPrefix(strings.TrimSpace(name), "#") {
			continue
		}
		key, value = strings.TrimSpace(name), strings.TrimSpace(value)
		switch value {
		case ">", "|", ">-", "|-":
			out[key] = ""
		default:
			out[key] = strings.Trim(value, `"'`)
		}
	}
	return out
}

// skillDirs lists where skills are looked for, in order: the person's own, then, in a trusted folder, the
// repository's and the working folder's.
func skillDirs(rootSkilsDirPath, cwd string) []string {
	dirs := []string{rootSkilsDirPath}
	homeDir, err := os.UserHomeDir()
	if err == nil {
		homeSkillsDir := filepath.Join(homeDir, ".agents", "skills")
		dirs = []string{homeSkillsDir, rootSkilsDirPath}
	}
	cwd = resolve(cwd)
	bases := []string{cwd}
	if root := gitRoot(cwd); root != "" && root != cwd {
		bases = []string{root, cwd}
	}
	for _, base := range bases {
		dirs = append(dirs, filepath.Join(base, "skills"), filepath.Join(base, ".agents", "skills"), filepath.Join(base, ".gogent", "skills"))
	}
	return dirs
}

// discoverSkills keeps one skill per name. A later directory (the project's) replaces an earlier one (the
// person's) but keeps its place in the list, so the index stays in a stable order.
func discoverSkills(rootSkillsDirPath, cwd string) []Skill {
	var skills []Skill
	found := map[string]struct{}{}
	dirs := skillDirs(rootSkillsDirPath, cwd)
	for _, root := range slices.Backward(dirs) {
		files, _ := filepath.Glob(filepath.Join(root, "*", "SKILL.md"))
		slices.Sort(files)
		for _, f := range files {
			contents, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			meta := frontMatter(string(contents))
			name := meta["name"]
			if name == "" {
				name = filepath.Base(filepath.Dir(f))
			}
			if _, ok := found[name]; !ok {
				skills = append(skills, Skill{Name: name, Description: util.Clip(strings.Join(strings.Fields(meta["description"]), " "), 1024),
					Path: f, ModelInvocation: modelInvocation(meta["disable-model-invocation"])})
				found[name] = struct{}{}
			}
		}
	}
	return skills
}

func modelInvocation(disable string) bool {
	switch strings.ToLower(strings.TrimSpace(disable)) {
	case "true", "yes", "1":
		return false
	}
	return true
}

// skillsIndex is the <skills> section of the first message: one line per skill, never a skill's body.
func skillsIndex(skills []Skill) string {
	var rows []string
	for _, s := range skills {
		if s.ModelInvocation {
			rows = append(rows, fmt.Sprintf("- %s: %s (%s)", s.Name, s.Description, s.Path))
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return "<skills>\nInstructions the person keeps for particular kinds of task, one file each. Read a " +
		"file when your task matches its description.\n" + strings.Join(rows, "\n") + "\n</skills>"
}

// expandSkillCommand turns `/name words` into the message it stands for when name is a skill, including one hidden
// from the model by disable-model-invocation: the person asked for it by name.
func expandSkillCommand(text string, skills []Skill) string {
	head, rest, _ := strings.Cut(strings.TrimSpace(text), " ")
	if !strings.HasPrefix(head, "/") {
		return text
	}
	name := strings.ToLower(head[1:])
	for _, s := range skills {
		if strings.ToLower(s.Name) == name {
			body := fmt.Sprintf("Use the `%s` skill: read %s first and follow it.\n\n$ARGUMENTS", name, s.Path)
			return strings.TrimSpace(strings.ReplaceAll(body, "$ARGUMENTS", strings.TrimSpace(rest)))
		}
	}
	return text
}
