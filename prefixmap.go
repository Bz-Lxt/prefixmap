package prefixmap

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

var (
	ErrEmptyPrefix = errors.New("prefixmap: empty prefix")
	ErrTooLong     = errors.New("prefixmap: prefix too long")
)

const maxPrefixLen = 64

// Map stores string prefixes and answers longest-prefix lookups.
type Map struct {
	mu    sync.Mutex
	items map[string]string
}

func New() *Map {
	return &Map{items: make(map[string]string)}
}

func (m *Map) Put(prefix, value string) error {
	if prefix == "" {
		return ErrEmptyPrefix
	}
	if len(prefix) > maxPrefixLen {
		return fmt.Errorf("prefixmap: oversized prefix: %s", ErrTooLong)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[prefix] = value
	return nil
}

func (m *Map) Get(key string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.items[key]
	return v, ok
}

func (m *Map) Longest(key string) (prefix, value string, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for p, v := range m.items {
		if strings.HasPrefix(key, p) && len(p) >= len(prefix) {
			if !ok || len(p) > len(prefix) {
				prefix, value, ok = p, v, true
			}
		}
	}
	return prefix, value, ok
}

func (m *Map) Prefixes() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.items))
	for p := range m.items {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (m *Map) Delete(prefix string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, prefix)
}
