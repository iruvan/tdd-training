package benchmark

import (
	basic "github.com/iruvan/tdd-training/1-basic"
	"testing"
)

func BenchmarkCalc1(b *testing.B) {
	for i := 0; i < b.N; i++ {
		basic.Calc1(10, 2)
	}
}

func BenchmarkCalc1V2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Calc1V2(10, 2)
	}
}

func BenchmarkCalc1V3(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Calc1V3(10, 2)
	}
}

func BenchmarkCalc1V4(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Calc1V4(10, 2)
	}
}
