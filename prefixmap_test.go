package prefixmap

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestLongestPrefersLonger(t *testing.T) {
	m := New()
	if err := m.Put("ab", "1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Put("a", "2"); err != nil {
		t.Fatal(err)
	}
	p, v, ok := m.Longest("abcd")
	if !ok || p != "ab" || v != "1" {
		t.Fatalf("got prefix=%q value=%q ok=%v", p, v, ok)
	}
}

func TestLongestMiss(t *testing.T) {
	m := New()
	if err := m.Put("ab", "1"); err != nil {
		t.Fatal(err)
	}
	_, _, ok := m.Longest("z")
	if ok {
		t.Fatal("want ok=false")
	}
}

func TestGetExact(t *testing.T) {
	m := New()
	if err := m.Put("ab", "1"); err != nil {
		t.Fatal(err)
	}
	v, ok := m.Get("ab")
	if !ok || v != "1" {
		t.Fatalf("got %q %v", v, ok)
	}
	if _, ok := m.Get("a"); ok {
		t.Fatal("exact miss should be false")
	}
}

func TestPutOverwrite(t *testing.T) {
	m := New()
	if err := m.Put("a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Put("a", "2"); err != nil {
		t.Fatal(err)
	}
	v, ok := m.Get("a")
	if !ok || v != "2" {
		t.Fatalf("got %q %v", v, ok)
	}
}

func TestEmptyPrefix(t *testing.T) {
	m := New()
	err := m.Put("", "x")
	if !errors.Is(err, ErrEmptyPrefix) {
		t.Fatalf("want ErrEmptyPrefix, got %v", err)
	}
}

func TestPrefixesCopyAndOrder(t *testing.T) {
	m := New()
	if err := m.Put("b", "1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Put("a", "2"); err != nil {
		t.Fatal(err)
	}
	got := m.Prefixes()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("want [a b], got %v", got)
	}
	got[0] = "zzz"
	again := m.Prefixes()
	if again[0] != "a" {
		t.Fatalf("internal mutated, got %v", again)
	}
}

func TestDelete(t *testing.T) {
	m := New()
	if err := m.Put("a", "1"); err != nil {
		t.Fatal(err)
	}
	m.Delete("a")
	if _, ok := m.Get("a"); ok {
		t.Fatal("deleted prefix still present")
	}
	m.Delete("missing")
}

func TestConcurrentPut(t *testing.T) {
	m := New()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := m.Put(fmt.Sprintf("p%d", i), "v"); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if len(m.Prefixes()) != 50 {
		t.Fatalf("got %d prefixes", len(m.Prefixes()))
	}
}
