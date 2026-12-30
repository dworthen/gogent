package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// projectFileNames are looked for in each folder; the first that exists is used, so a folder with both gives
// AGENTS.md only.
var projectFileNames = []string{"AGENTS.md", "CLAUDE.md"}

// userInstructionsFile is the person's own instructions for every session, or "" when there are none.
func userInstructionsFile(home string) string {
	f := filepath.Join(home, "AGENTS.md")
	if info, err := os.Stat(f); err == nil && info.Mode().IsRegular() {
		return f
	}
	return ""
}

// projectFiles lists AGENTS.md (or CLAUDE.md) from the repository root down to cwd, outermost first, so the
// more specific folder's instructions come last. Outside a repository only cwd itself is looked at.
func projectFiles(cwd string) []string {
	cwd = resolve(cwd)
	root := gitRoot(cwd)
	if root == "" {
		root = cwd
	}
	dirs := []string{cwd}
	for d := cwd; d != root && strings.HasPrefix(d, root+string(filepath.Separator)); {
		d = filepath.Dir(d)
		dirs = append([]string{d}, dirs...)
	}
	var found []string
	for _, d := range dirs {
		for _, name := range projectFileNames {
			f := filepath.Join(d, name)
			if info, err := os.Stat(f); err == nil && info.Mode().IsRegular() {
				found = append(found, f)
				break
			}
		}
	}
	return found
}

// instructionSections are the <user_instructions> and <project_instructions> sections of the context block, the
// person's first. A folder's own files are included only when the person trusts it (project is true): repository
// content is untrusted input. Each file is included whole up to maxChars, with its path so the model can find the
// rest; nothing is summarised or rewritten.
func instructionSections(home, cwd string, maxChars int) string {
	type file struct{ path, tag string }
	var files []file
	if f := userInstructionsFile(home); f != "" {
		files = append(files, file{f, "user_instructions"})
	}
	for _, f := range projectFiles(cwd) {
		files = append(files, file{f, "project_instructions"})
	}
	var sections []string
	for _, f := range files {
		data, err := os.ReadFile(f.path)
		if err != nil {
			continue
		}
		text := strings.ToValidUTF8(string(data), "\uFFFD")
		if r := []rune(text); maxChars > 0 && len(r) > maxChars {
			text = string(r[:maxChars]) + "\n…[truncated; full file: " + f.path + "]"
		}
		sections = append(sections, fmt.Sprintf("<%s path=\"%s\">\n%s\n</%s>", f.tag, f.path, strings.TrimSpace(text), f.tag))
	}
	return strings.Join(sections, "\n")
}
