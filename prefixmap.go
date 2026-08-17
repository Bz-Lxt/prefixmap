package prefixmap

import (
	"errors"
	"runtime"
	"sort"
	"strings"
	"sync"
)

var ErrEmptyPrefix = errors.New("prefixmap: empty prefix")

// Map stores string prefixes and answers longest-prefix lookups.
type Map struct {
	mu      sync.Mutex
	items   map[string]string
	order   []string
	scratch []string
}

func New() *Map {
	return &Map{items: make(map[string]string)}
}

func (m *Map) Put(prefix, value string) error {
	if prefix == "" {
		return ErrEmptyPrefix
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.items[prefix]; !exists {
		m.order = append(m.order, prefix)
	}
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
	if _, ok := m.items[prefix]; !ok {
		return
	}
	delete(m.items, prefix)
	for i, p := range m.order {
		if p == prefix {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}

func (m *Map) Order() []string {
	m.mu.Lock()
	n := len(m.order)
	if cap(m.scratch) < n {
		m.scratch = make([]string, n)
	} else {
		m.scratch = m.scratch[:n]
	}
	copy(m.scratch, m.order)
	m.mu.Unlock()
	runtime.Gosched()
	return m.scratch
}
