package server

import (
	"math"
	"testing"
)

func TestEstimatedHashRateUnits(t *testing.T) {
	// At difficulty 300 and a five-minute target, expected hashes per block
	// are 300 * 2^32, so the estimate is exactly 2^32 H/s.
	got := estimatedHashRate(300)
	if math.Abs(got-math.Exp2(32)) > 1 {
		t.Fatalf("hash rate = %f H/s", got)
	}
}
