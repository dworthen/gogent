package util

import "testing"

func TestMatchesAny(t *testing.T) {
	cases := []struct {
		name     string
		patterns []string
		path     string
		want     bool
	}{
		{"doublestar root file", []string{"**/*.md"}, "a.md", true},
		{"doublestar nested file", []string{"**/*.md"}, "a/b/c.md", true},
		{"directory scoped", []string{"public/**"}, "public/x/y.md", true},
		{"directory scoped miss", []string{"public/**"}, "private/y.md", false},
		{"backslash path", []string{"public/**/*.md"}, "public\\x\\y.md", true},
		{"second pattern matches", []string{"*.txt", "docs/*.md"}, "docs/a.md", true},
		{"no match", []string{"*.txt"}, "a.md", false},
		{"empty patterns", []string{}, "a.md", false},
		{"nil patterns", nil, "a.md", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := MatchesAny(c.patterns, c.path)
			if err != nil {
				t.Fatalf("MatchesAny(%v, %q) error: %v", c.patterns, c.path, err)
			}
			if got != c.want {
				t.Fatalf("MatchesAny(%v, %q) = %v, want %v", c.patterns, c.path, got, c.want)
			}
		})
	}
}

func TestMatchesAnyBadPattern(t *testing.T) {
	if _, err := MatchesAny([]string{"[a-"}, "a.md"); err == nil {
		t.Fatal("expected error for malformed pattern")
	}
}
