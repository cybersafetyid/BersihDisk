package analyzer

import (
	"path/filepath"
	"strings"
	"sync"
)

// cacheFrom is the smallest folder worth remembering: anything smaller is quick
// to measure again, and a whole drive holds millions of them.
const cacheFrom = 8 << 20

// Cache remembers the folder sizes of earlier listings, so opening a folder that
// was already measured as part of its parent does not walk it again.
type Cache struct {
	mu    sync.RWMutex
	sizes map[string]int64
}

// NewCache returns an empty cache.
func NewCache() *Cache { return &Cache{sizes: map[string]int64{}} }

func (c *Cache) get(dir string) (int64, bool) {
	if c == nil {
		return 0, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	size, ok := c.sizes[dir]
	return size, ok
}

func (c *Cache) put(dir string, size int64) {
	if c == nil || size < cacheFrom {
		return
	}
	c.mu.Lock()
	c.sizes[dir] = size
	c.mu.Unlock()
}

// Clear forgets every size.
func (c *Cache) Clear() {
	c.mu.Lock()
	c.sizes = map[string]int64{}
	c.mu.Unlock()
}

// Forget drops what a change at any of paths made stale: the path, what is inside
// it and the folders above it.
func (c *Cache) Forget(paths []string) {
	if len(paths) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	sep := string(filepath.Separator)
	under := func(child, dir string) bool {
		return child == dir || strings.HasPrefix(child, strings.TrimSuffix(dir, sep)+sep)
	}
	for dir := range c.sizes {
		for _, p := range paths {
			if p = filepath.Clean(p); under(dir, p) || under(p, dir) {
				delete(c.sizes, dir)
				break
			}
		}
	}
}
