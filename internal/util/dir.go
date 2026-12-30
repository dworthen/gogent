package util

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type DirectorySpecifier struct {
	Directory string   `json:"directory"`
	Includes  []string `json:"includes"`
	Excludes  []string `json:"excludes"`
}

// MatchesAny reports whether path matches any of the doublestar glob patterns.
// Backslashes in path are normalized to forward slashes before matching.
// An empty patterns slice matches nothing.
func MatchesAny(patterns []string, path string) (bool, error) {
	path = strings.ReplaceAll(path, "\\", "/")
	for _, pattern := range patterns {
		matched, err := doublestar.Match(pattern, path)
		if err != nil {
			return false, fmt.Errorf("error matching pattern %s with path %s: %w", pattern, path, err)
		}
		if matched {
			return true, nil
		}
	}
	return false, nil
}

func ListDirectories(rootDirectory string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(rootDirectory, func(p string, info fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error visiting path %s: %w", p, err)
		}
		relPath, err := filepath.Rel(rootDirectory, p)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}
		relPath = filepath.ToSlash(relPath)

		segments := strings.Split(relPath, "/")
		if info.IsDir() && len(segments) == 1 {
			dirs = append(dirs, info.Name())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(dirs)
	return dirs, nil
}

func WalkDir(directories []DirectorySpecifier) (map[string]string, error) {
	result := make(map[string]string)

	for _, d := range directories {
		directory, err := ResolvePath(d.Directory)
		if err != nil {
			return nil, err
		}
		if exists, err := PathExists(directory); err != nil {
			return nil, err
		} else if !exists {
			return nil, fmt.Errorf("directory does not exist %s", directory)
		}

		err = filepath.WalkDir(directory, func(path string, info fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf("error visiting path %s: %w", path, err)
			}
			if !info.IsDir() {
				path = filepath.ToSlash(path)
				relPath, err := filepath.Rel(directory, path)
				if err != nil {
					return fmt.Errorf("error getting relative path for %s: %w", path, err)
				}
				relPath = filepath.ToSlash(relPath)

				include := len(d.Includes) == 0
				for _, pattern := range d.Includes {
					matched, err := doublestar.Match(pattern, relPath)
					if err != nil {
						return fmt.Errorf("error matching pattern %s with path %s: %w", pattern, relPath, err)
					}
					if matched {
						include = true
						break
					}
				}
				if !include {
					return nil
				}

				exclude := false
				for _, pattern := range d.Excludes {
					matched, err := doublestar.Match(pattern, relPath)
					if err != nil {
						return fmt.Errorf("error matching pattern %s with path %s: %w", pattern, relPath, err)
					}
					if matched {
						exclude = true
						break
					}
				}
				if exclude {
					return nil
				}

				result[path] = relPath
			}
			return nil
		})
		if err != nil {
			return nil, err
		}

	}
	return result, nil
}

func CopyFS(fsys fs.FS, dest string, overwrite bool) error {
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		target, err := ResolvePath(dest, path)
		if err != nil {
			return err
		}

		exists, err := PathExists(target)
		if err != nil {
			return err
		}
		if exists && !overwrite {
			return nil
		}

		if d.IsDir() {
			return os.MkdirAll(target, 0o777)
		}

		src, err := fsys.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()

		dst, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o666)
		if err != nil {
			return err
		}
		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			return err
		}
		return dst.Close()
	})
}
