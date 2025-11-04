package main

import (
	"strconv"
	"testing"
)

func BenchmarkDot(b *testing.B) {
	b.Run("testBenchDraw", func(b *testing.B) {
		for i := 0; i < 100; i++ {
			writePrice("100")
		}
	})
	// 16549132 ns
	b.Run("Parallel", func(b *testing.B) {
		b.N = 1000
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				for i := 0; i < 100; i++ {
					writePrice(strconv.Itoa(i))
				}
			}
		})
	})
}
