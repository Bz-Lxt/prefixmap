package prefixmap_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/prefixmap"
)

func TestOrderListingsStayIndependent(t *testing.T) {
	m := prefixmap.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if err := m.Put(fmt.Sprintf("p%d", i), "v"); err != nil {
				t.Error(err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if got := len(m.Prefixes()); got != n {
		t.Fatalf("Prefixes=%d want %d", got, n)
	}
	first := m.Order()
	second := m.Order()
	if len(first) < 1 || len(second) < 1 {
		t.Fatalf("empty listings first=%d second=%d", len(first), len(second))
	}
	idx := 0
	if len(first) > 3 {
		idx = 2
	}
	first[idx] = "mutated"
	if second[idx] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
