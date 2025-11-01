package pokecache

import (
	"testing"
	"time"
)

func TestCache_reapLoop(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		cinterval time.Duration
		// Named input parameters for target function.
		interval time.Duration
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCache(tt.cinterval)
			c.reapLoop(tt.interval)
		})
	}
}
