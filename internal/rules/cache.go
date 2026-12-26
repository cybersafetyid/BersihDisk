package rules

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"bersihdisk/internal/safety"
)

// CacheMatcher says whether a path is regenerable cache: a location the cleaner
// itself would tick by default, or something inside one. The drive analyzer
// limits its bulk selection to these, because "not protected" alone also covers
// the user's own work.
//
// It remembers its answers, so use one per listing. Not safe for concurrent use.
type CacheMatcher struct {
	rules []Rule
	home  map[string]bool // cache locations below the home folder
	seen  map[string]bool // directory -> answer
}

// NewCacheMatcher builds a matcher for the given home folder.
func NewCacheMatcher(home string) *CacheMatcher {
	m := &CacheMatcher{home: map[string]bool{}, seen: map[string]bool{}}
	for _, r := range All() {
		if r.OptIn || (r.Risk != "" && r.Risk != safety.Safe) {
			continue
		}
		m.rules = append(m.rules, r)
		if home == "" {
			continue
		}
		for _, p := range r.ExpandHome(home) {
			// A hint can raise one location of a safe category (~/.m2/repository).
			if r.Assess(p).Level == safety.Safe {
				m.home[foldPath(p)] = true
			}
		}
	}
	return m
}

func foldPath(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(p)
	}
	return p
}

// Match reports whether path is a cache location or lies inside one.
func (m *CacheMatcher) Match(path string) bool {
	path = filepath.Clean(path)
	if v, ok := m.seen[path]; ok {
		return v
	}
	parent := filepath.Dir(path)
	v := m.home[foldPath(path)] || m.isProjectCache(path) || (parent != path && m.Match(parent))
	m.seen[path] = v
	return v
}

// isProjectCache reports whether path is itself a build or dependency folder of
// a real project: the name, the content filter and the project marker all agree.
func (m *CacheMatcher) isProjectCache(path string) bool {
	// Slashes are converted last: foldPath cleans them back on Windows.
	slash := filepath.ToSlash(foldPath(path))
	name := filepath.Base(path)
	for i := range m.rules {
		r := &m.rules[i]
		for _, pattern := range r.dirNames {
			if !strings.HasSuffix(slash, "/"+filepath.ToSlash(foldPath(pattern))) {
				continue
			}
			if f := r.ContentFilterFor(name); f != nil {
				ents, err := os.ReadDir(path)
				if err != nil {
					continue
				}
				names := make([]string, len(ents))
				for j, e := range ents {
					names[j] = e.Name()
				}
				if !f(names) {
					continue
				}
			}
			if st, err := os.Lstat(path); err == nil && st.IsDir() && r.Assess(path).Level == safety.Safe {
				return true
			}
		}
	}
	return false
}
