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

//go:embed workflows/*
var workflowFiles embed.FS

type Workflow struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

func initWorkflowFiles(rootWorkflowDir string) error {
	sub, err := fs.Sub(workflowFiles, "workflows")
	if err != nil {
		return err
	}

	err = util.CopyFS(sub, rootWorkflowDir, false)
	if err != nil {
		return err
	}

	return nil
}

func renderWorkflow(template string, transcriptPath string) string {
	return strings.NewReplacer(
		"{transcript_path}", transcriptPath,
		"{image_part}", `a user item whose content is a list of parts, e.g. `+
			`{"role":"user","content":[{"type":"text","text":"screenshot"},`+
			`{"type":"image_url","image_url":{"url":"file:///abs/path.png"}}]} `+
			`(a file:// URL, an absolute path or a data:image/...;base64 URL; images only work on user items)`,
	).Replace(template)
}

func workflowDirs(workflowRootDir, cwd string) []string {
	dirs := []string{workflowRootDir}
	cwd = resolve(cwd)
	bases := []string{cwd}
	if root := gitRoot(cwd); root != "" && root != cwd {
		bases = []string{root, cwd}
	}
	for _, base := range bases {
		dirs = append(dirs, filepath.Join(base, ".agents", "workflows"), filepath.Join(base, ".gogent", "workflows"))
	}
	return dirs
}

func discoverWorkflows(workflowRootDir, cwd string) ([]Workflow, error) {
	var workflows []Workflow
	found := map[string]struct{}{}
	for _, dir := range slices.Backward(workflowDirs(workflowRootDir, cwd)) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				name := entry.Name()
				path := filepath.Join(dir, name, "WORKFLOW.md")
				contents, err := os.ReadFile(path)
				if err != nil {
					continue
				}
				if _, err := os.Stat(path); err == nil {
					if _, ok := found[name]; !ok {
						workflows = append(workflows, Workflow{
							Name:        name,
							Path:        path,
							Description: string(contents),
						})
						found[name] = struct{}{}
					}
				}
			}
		}
	}
	return workflows, nil
}

func getWorkflow(workflowRootDir, cwd, name, transcriptPath string) (string, error) {

	for _, dir := range slices.Backward(workflowDirs(workflowRootDir, cwd)) {
		path := filepath.Join(dir, name, "WORKFLOW.md")
		contents, err := os.ReadFile(path)
		if err == nil {
			return renderWorkflow(string(contents), transcriptPath), nil
		}
	}
	return "", fmt.Errorf("could not locate workflow %s", name)
}
