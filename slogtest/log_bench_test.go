package slogtest_test

import (
	"fmt"
	"testing"
)

// Records after the found one must not make a check slower.
func BenchmarkLog_Has(b *testing.B) {
	for _, records := range []int{10, 1000} {
		logger, log, _ := newLog()
		logger.Info("first")
		for range records - 2 {
			logger.Info("msg", "id", 1)
		}
		logger.Info("last")

		for _, msg := range []string{"first", "last"} {
			b.Run(fmt.Sprintf("%d records/%s", records, msg), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if !log.Has(msg) {
						b.Fatal("not found")
					}
				}
			})
		}
	}
}
