package ratios

import (
	"fmt"
	"math"
	"math/big"
	"testing"
)

func TestBuildChainRatios(t *testing.T) {
	tests := []struct {
		name     string
		a, b     *big.Rat
		expected []int64
	}{
		{
			name:     "big ints 1234 and 37",
			a:        new(big.Rat).SetInt(big.NewInt(1234)),
			b:        new(big.Rat).SetInt(big.NewInt(37)),
			expected: []int64{33, 2, 1, 5, 2},
		},
		{
			name:     "Pi and 1",
			a:        new(big.Rat).SetFloat64(math.Pi),
			b:        new(big.Rat).SetInt(big.NewInt(1)),
			expected: []int64{3, 7, 15, 1, 292, 1, 1, 1, 2},
		},
		{
			name:     "E and 1",
			a:        new(big.Rat).SetFloat64(math.E),
			b:        new(big.Rat).SetInt(big.NewInt(1)),
			expected: []int64{2, 1, 2, 1, 1, 4, 1, 1, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildChainRatios(tt.a, tt.b)

			maxCheck := len(tt.expected)
			fmt.Printf("Result len: %d", len(result))
			if len(result) < maxCheck {
				maxCheck = len(result)
			}

			for i := 0; i < maxCheck; i++ {
				if result[i].Cmp(big.NewInt(tt.expected[i])) != 0 {
					t.Errorf("At position %d: expected %d, got %s",
						i, tt.expected[i], result[i].String())
				}
			}
		})
	}
}

func TestTransformChainRatios(t *testing.T) {
	ratiosArr := []*big.Int{
		big.NewInt(33),
		big.NewInt(2),
		big.NewInt(1),
		big.NewInt(5),
		big.NewInt(2),
	}

	p, q := TransformChainRatios(ratiosArr)

	expectedP := []int64{0, 1, 33, 67, 100, 567, 1234}
	expectedQ := []int64{1, 0, 1, 2, 3, 17, 37}

	if len(p) != len(expectedP) {
		t.Errorf("Expected p length %d, got %d", len(expectedP), len(p))
	}

	if len(q) != len(expectedQ) {
		t.Errorf("Expected q length %d, got %d", len(expectedQ), len(q))
	}

	for i := 0; i < len(expectedP) && i < len(p); i++ {
		if p[i].Cmp(big.NewInt(expectedP[i])) != 0 {
			t.Errorf("p[%d]: expected %d, got %s", i, expectedP[i], p[i].String())
		}
	}

	for i := 0; i < len(expectedQ) && i < len(q); i++ {
		if q[i].Cmp(big.NewInt(expectedQ[i])) != 0 {
			t.Errorf("q[%d]: expected %d, got %s", i, expectedQ[i], q[i].String())
		}
	}

	finalP := p[len(p)-1]
	finalQ := q[len(q)-1]

	left := new(big.Int).Mul(big.NewInt(1234), finalQ)
	right := new(big.Int).Mul(finalP, big.NewInt(37))

	if left.Cmp(right) != 0 {
		t.Errorf("Final convergent %s/%s does not equal 1234/37", finalP.String(), finalQ.String())
	}
}
