package main

import (
	"fmt"
	"os"

	"github.com/Bz-Lxt/prefixmap"
)

func main() {
	m := prefixmap.New()
	_ = m.Put("ab", "1")
	_ = m.Put("a", "2")
	key := "abcd"
	if len(os.Args) > 1 {
		key = os.Args[1]
	}
	p, v, ok := m.Longest(key)
	fmt.Println(p, v, ok)
}
