package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"
)

// 要被测试的函数
func Fibonacci(n int) int {
	if n < 2 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

// 基础Benchmark测试示例
func BenchmarkFibonacci10(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(10)
	}
}

// 1. 基础基准测试 - 计算斐波那契数列
func BenchmarkFibonacci(b *testing.B) {
	tests := []struct {
		name string
		n    int
	}{
		{"Fib15", 15},
		{"Fib20", 20},
		{"Fib25", 25},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				Fibonacci(tt.n)
			}
		})
	}
}

// 2. 内存分配基准测试
func BenchmarkMemoryAllocation(b *testing.B) {
	b.Run("NoPreAllocation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s := make([]int, 0)
			for j := 0; j < 10000; j++ {
				s = append(s, j)
			}
		}
	})

	b.Run("WithPreAllocation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s := make([]int, 0, 10000)
			for j := 0; j < 10000; j++ {
				s = append(s, j)
			}
		}
	})
}

// 3. 并发基准测试
func BenchmarkConcurrentOperations(b *testing.B) {
	b.Run("Sequential", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			result := 0
			for j := 0; j < 1000; j++ {
				result += j * j
			}
		}
	})

	b.Run("Parallel", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				result := 0
				for j := 0; j < 1000; j++ {
					result += j * j
				}
			}
		})
	})
}

// 4. 重置计时器 - 跳过初始化操作
func BenchmarkWithTimerControl(b *testing.B) {
	// 模拟耗时的初始化
	data := make([]int, 1000000)
	for i := range data {
		data[i] = rand.Intn(1000)
	}

	b.ResetTimer() // 重置计时器，跳过初始化时间

	for i := 0; i < b.N; i++ {
		sum := 0
		for _, v := range data {
			sum += v
		}
		_ = sum
	}
}

// 5. 精确测量操作时间
func BenchmarkSingleOperation(b *testing.B) {
	b.Run("WithSleep", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			time.Sleep(1 * time.Millisecond)
		}
	})

	b.Run("ComplexCalculation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = fmt.Sprintf("%d", i*i*i)
		}
	})
}

// 6. 测试不同实现方式的性能
func BenchmarkDifferentImplementations(b *testing.B) {
	b.Run("StringConcatenation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			s := ""
			for j := 0; j < 100; j++ {
				s += fmt.Sprintf("%d", j)
			}
		}
	})

	b.Run("StringBuilder", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var s string
			builder := make([]byte, 0, 300)
			for j := 0; j < 100; j++ {
				builder = append(builder, fmt.Sprintf("%d", j)...)
			}
			s = string(builder)
			_ = s
		}
	})
}

// 7. 带参数化的基准测试
func BenchmarkWithParameter(b *testing.B) {
	size := []int{100, 1000, 10000}
	for _, s := range size {
		b.Run(fmt.Sprintf("Size%d", s), func(b *testing.B) {
			slice := make([]int, s)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := range slice {
					slice[j] = j * 2
				}
			}
		})
	}
}

// 8. 测试IO操作性能
func BenchmarkFileOperations(b *testing.B) {
	b.Run("WriteToTempFile", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			f := mustCreateTempFile(b)
			_, err := f.Write(make([]byte, 4096))
			if err != nil {
				b.Fatal(err)
			}
			_ = f.Close()
		}
	})
}

func mustCreateTempFile(b *testing.B) *os.File {
	f, err := os.CreateTemp("", "benchmark")
	if err != nil {
		b.Fatal(err)
	}
	return f
}

// 9. 测试JSON编码/解码性能
type Person struct {
	Name    string
	Age     int
	Address string
}

func BenchmarkJSONOperations(b *testing.B) {
	p := Person{
		Name:    "John Doe",
		Age:     30,
		Address: "123 Main St",
	}

	b.Run("Marshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := json.Marshal(p)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Unmarshal", func(b *testing.B) {
		data, _ := json.Marshal(p)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var p2 Person
			err := json.Unmarshal(data, &p2)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}
