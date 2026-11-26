package hello_test

import (
	"testing"

	"github.com/logica0419/sss-simd-accelaration/experiments/hello"
)

func BenchmarkHello(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = hello.Hello()
	}
}
