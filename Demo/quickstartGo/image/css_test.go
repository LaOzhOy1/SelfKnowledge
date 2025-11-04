package main

import (
	"strconv"
	"testing"
)

// 1609602
func BenchmarkWriteCss(b *testing.B) {
	b.N = 1000
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			for i := 0; i < 100; i++ {
				writePriceCss(strconv.Itoa(i))
			}
		}
	})
}
