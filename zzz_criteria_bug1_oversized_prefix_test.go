package prefixmap_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Bz-Lxt/prefixmap"
)

func TestOversizedPrefixMatchesSentinel(t *testing.T) {
	m := prefixmap.New()
	ok := strings.Repeat("p", 64)
	if err := m.Put(ok, "v"); err != nil {
		t.Fatalf("64-byte prefix should be accepted: %v", err)
	}
	long := strings.Repeat("p", 65)
	err := m.Put(long, "v")
	if !errors.Is(err, prefixmap.ErrTooLong) {
		t.Fatalf("want ErrTooLong, got %v", err)
	}
	if _, found := m.Get(long); found {
		t.Fatal("oversized prefix should not be stored")
	}
}
