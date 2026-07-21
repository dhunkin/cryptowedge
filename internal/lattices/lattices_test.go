package lattices

import (
	"fmt"
	"math/big"
	"testing"
)

func TestVec_NormSquared(t *testing.T) {
	w := &Workspace{}

	tests := []struct {
		name     string
		vec      Vec
		expected string
	}{
		{
			name:     "Empty vector",
			vec:      Vec{},
			expected: "0",
		},
		{
			name:     "Single item element",
			vec:      Vec{big.NewInt(3)},
			expected: "9",
		},
		{
			name:     "Positive numbers vector",
			vec:      Vec{big.NewInt(2), big.NewInt(3), big.NewInt(4)},
			expected: "29",
		},
		{
			name:     "Mixed sign numbers vector",
			vec:      Vec{big.NewInt(-2), big.NewInt(3), big.NewInt(-4)},
			expected: "29",
		},
		{
			name: "Bigger numbers vector",
			vec: Vec{
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(10), nil),
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(10), nil),
			},
			expected: "200000000000000000000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := new(big.Int)
			w.NormSquared(result, tt.vec)

			expected := new(big.Int)
			expected.SetString(tt.expected, 10)

			if result.Cmp(expected) != 0 {
				t.Errorf("NormSquared() = %v, want %v", result, expected)
			}
		})
	}
}

func TestVec_NormSquared_DoesNotModify(t *testing.T) {
	w := &Workspace{}

	original := Vec{
		big.NewInt(2),
		big.NewInt(3),
	}

	copyVec := make(Vec, len(original))
	for i, v := range original {
		copyVec[i] = new(big.Int).Set(v)
	}

	result := new(big.Int)
	w.NormSquared(result, original)

	for i := range original {
		if original[i].Cmp(copyVec[i]) != 0 {
			t.Errorf("vector was modified: original[%d] = %v, expected %v",
				i, original[i], copyVec[i])
		}
	}
}

func FuzzVec_NormSquared(f *testing.F) {
	w := &Workspace{}

	f.Add(int64(1), int64(2), int64(3))
	f.Add(int64(-1), int64(-2), int64(-3))
	f.Add(int64(0), int64(0), int64(0))

	f.Fuzz(func(t *testing.T, a, b, c int64) {
		v := Vec{
			big.NewInt(a),
			big.NewInt(b),
			big.NewInt(c),
		}

		result := new(big.Int)
		w.NormSquared(result, v)

		if result.Sign() < 0 {
			t.Errorf("squared norm has to be positive, got: %v", result)
		}
	})
}

func TestVec_Dot(t *testing.T) {
	w := &Workspace{}

	tests := []struct {
		name     string
		a        Vec
		b        Vec
		expected *big.Int
	}{
		{
			name:     "Empty vectors",
			a:        Vec{},
			b:        Vec{},
			expected: big.NewInt(0),
		},
		{
			name:     "Zero vector",
			a:        Vec{big.NewInt(1), big.NewInt(2), big.NewInt(3)},
			b:        Vec{big.NewInt(0), big.NewInt(0), big.NewInt(0)},
			expected: big.NewInt(0),
		},
		{
			name:     "Regular dot",
			a:        Vec{big.NewInt(1), big.NewInt(2), big.NewInt(3)},
			b:        Vec{big.NewInt(4), big.NewInt(5), big.NewInt(6)},
			expected: big.NewInt(32),
		},
		{
			name:     "Negative numbers",
			a:        Vec{big.NewInt(-1), big.NewInt(2), big.NewInt(-3)},
			b:        Vec{big.NewInt(4), big.NewInt(-5), big.NewInt(6)},
			expected: big.NewInt(-32),
		},
		{
			name:     "Ortho vectors",
			a:        Vec{big.NewInt(1), big.NewInt(0), big.NewInt(0)},
			b:        Vec{big.NewInt(0), big.NewInt(1), big.NewInt(0)},
			expected: big.NewInt(0),
		},
		{
			name: "Bigger numbers",
			a: Vec{
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(3), nil),
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(3), nil),
			},
			b: Vec{
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(3), nil),
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(3), nil),
			},
			expected: big.NewInt(2000000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := new(big.Int)
			w.Dot(result, tt.a, tt.b)

			if result.Cmp(tt.expected) != 0 {
				t.Errorf("Dot() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestVec_Dot_DoesNotModifyVectors(t *testing.T) {
	w := &Workspace{}

	a := Vec{big.NewInt(1), big.NewInt(2), big.NewInt(3)}
	b := Vec{big.NewInt(4), big.NewInt(5), big.NewInt(6)}

	aCopy := make(Vec, len(a))
	bCopy := make(Vec, len(b))
	for i := range a {
		aCopy[i] = new(big.Int).Set(a[i])
	}
	for i := range b {
		bCopy[i] = new(big.Int).Set(b[i])
	}

	result := new(big.Int)
	w.Dot(result, a, b)

	for i := range a {
		if a[i].Cmp(aCopy[i]) != 0 {
			t.Errorf("vector a has been changed: a[%d] = %v, expected %v", i, a[i], aCopy[i])
		}
	}

	for i := range b {
		if b[i].Cmp(bCopy[i]) != 0 {
			t.Errorf("vector b has been changed: b[%d] = %v, expected %v", i, b[i], bCopy[i])
		}
	}
}

func TestVec_Dot_Commutative(t *testing.T) {
	w := &Workspace{}

	a := Vec{big.NewInt(2), big.NewInt(3), big.NewInt(4)}
	b := Vec{big.NewInt(5), big.NewInt(6), big.NewInt(7)}

	result1 := new(big.Int)
	w.Dot(result1, a, b)

	result2 := new(big.Int)
	w.Dot(result2, b, a)

	if result1.Cmp(result2) != 0 {
		t.Errorf("dot operation has to be commutative: a·b = %v, b·a = %v", result1, result2)
	}
}

func TestVec_Dot_Distributive(t *testing.T) {
	w := &Workspace{}

	a := Vec{big.NewInt(1), big.NewInt(2)}
	b := Vec{big.NewInt(3), big.NewInt(4)}
	c := Vec{big.NewInt(5), big.NewInt(6)}

	sum := make(Vec, len(a))
	for i := range a {
		sum[i] = new(big.Int).Add(a[i], b[i])
	}

	result1 := new(big.Int)
	w.Dot(result1, sum, c)

	ac := new(big.Int)
	w.Dot(ac, a, c)

	bc := new(big.Int)
	w.Dot(bc, b, c)

	result2 := new(big.Int).Add(ac, bc)

	if result1.Cmp(result2) != 0 {
		t.Errorf("dot operation has to be distributive: (a+b)·c = %v, a·c + b·c = %v", result1, result2)
	}
}

func TestWorkspace_SubMul(t *testing.T) {
	w := &Workspace{}

	tests := []struct {
		name     string
		res      Vec
		s        *big.Int
		v        Vec
		expected Vec
	}{
		{
			name: "Subtract zero times vector (no change)",
			res: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
			s: big.NewInt(0),
			v: Vec{
				big.NewInt(1),
				big.NewInt(2),
				big.NewInt(3),
			},
			expected: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
		},
		{
			name: "Subtract one times vector (res - v)",
			res: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
			s: big.NewInt(1),
			v: Vec{
				big.NewInt(1),
				big.NewInt(2),
				big.NewInt(3),
			},
			expected: Vec{
				big.NewInt(4),
				big.NewInt(8),
				big.NewInt(12),
			},
		},
		{
			name: "Subtract negative one times vector (res + v)",
			res: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
			s: big.NewInt(-1),
			v: Vec{
				big.NewInt(1),
				big.NewInt(2),
				big.NewInt(3),
			},
			expected: Vec{
				big.NewInt(6),
				big.NewInt(12),
				big.NewInt(18),
			},
		},
		{
			name: "Subtract two times vector (res - 2v)",
			res: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
			s: big.NewInt(2),
			v: Vec{
				big.NewInt(1),
				big.NewInt(2),
				big.NewInt(3),
			},
			expected: Vec{
				big.NewInt(3),
				big.NewInt(6),
				big.NewInt(9),
			},
		},
		{
			name: "Subtract negative two times vector (res + 2v)",
			res: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
			s: big.NewInt(-2),
			v: Vec{
				big.NewInt(1),
				big.NewInt(2),
				big.NewInt(3),
			},
			expected: Vec{
				big.NewInt(7),
				big.NewInt(14),
				big.NewInt(21),
			},
		},
		{
			name: "Subtract with negative numbers",
			res: Vec{
				big.NewInt(-5),
				big.NewInt(10),
				big.NewInt(-15),
			},
			s: big.NewInt(3),
			v: Vec{
				big.NewInt(2),
				big.NewInt(-3),
				big.NewInt(4),
			},
			expected: Vec{
				big.NewInt(-11),
				big.NewInt(19),
				big.NewInt(-27),
			},
		},
		{
			name: "Subtract with large multiplier and values",
			res: Vec{
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(6), nil),
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(6), nil),
			},
			s: big.NewInt(0).Exp(big.NewInt(10), big.NewInt(3), nil),
			v: Vec{
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(2), nil),
				big.NewInt(0).Exp(big.NewInt(10), big.NewInt(2), nil),
			},
			expected: Vec{
				big.NewInt(900000),
				big.NewInt(900000),
			},
		},
		{
			name: "Subtract with zero vector",
			res: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
			s: big.NewInt(5),
			v: Vec{
				big.NewInt(0),
				big.NewInt(0),
				big.NewInt(0),
			},
			expected: Vec{
				big.NewInt(5),
				big.NewInt(10),
				big.NewInt(15),
			},
		},
		{
			name:     "Subtract with empty vectors",
			res:      Vec{},
			s:        big.NewInt(5),
			v:        Vec{},
			expected: Vec{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultCopy := make(Vec, len(tt.res))
			for i := range tt.res {
				resultCopy[i] = new(big.Int).Set(tt.res[i])
			}

			w.SubMul(tt.res, tt.s, tt.v)

			for i := range tt.res {
				if tt.res[i].Cmp(tt.expected[i]) != 0 {
					t.Errorf("SubMul()[%d] = %v, expected %v", i, tt.res[i], tt.expected[i])
				}
			}
		})
	}
}

func TestBasis_Swap(t *testing.T) {
	tests := []struct {
		name     string
		b        *Basis
		i1, i2   int
		expected *Basis
	}{
		{
			name: "Swap first two rows",
			b: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(2)},
					Vec{big.NewInt(3), big.NewInt(4)},
				},
			},
			i1: 0,
			i2: 1,
			expected: &Basis{
				rows: Mat{
					Vec{big.NewInt(3), big.NewInt(4)},
					Vec{big.NewInt(1), big.NewInt(2)},
				},
			},
		},
		{
			name: "Swap same index (no change)",
			b: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(2)},
					Vec{big.NewInt(3), big.NewInt(4)},
				},
			},
			i1: 0,
			i2: 0,
			expected: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(2)},
					Vec{big.NewInt(3), big.NewInt(4)},
				},
			},
		},
		{
			name: "Swap with larger basis",
			b: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(2), big.NewInt(3)},
					Vec{big.NewInt(4), big.NewInt(5), big.NewInt(6)},
					Vec{big.NewInt(7), big.NewInt(8), big.NewInt(9)},
				},
			},
			i1: 0,
			i2: 2,
			expected: &Basis{
				rows: Mat{
					Vec{big.NewInt(7), big.NewInt(8), big.NewInt(9)},
					Vec{big.NewInt(4), big.NewInt(5), big.NewInt(6)},
					Vec{big.NewInt(1), big.NewInt(2), big.NewInt(3)},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.b.Swap(tt.i1, tt.i2)

			for i := range tt.b.rows {
				for j := range tt.b.rows[i] {
					if tt.b.rows[i][j].Cmp(tt.expected.rows[i][j]) != 0 {
						t.Errorf("Swap() = %v, expected %v", tt.b.rows, tt.expected.rows)
						return
					}
				}
			}
		})
	}
}

func TestWorkspace_LagrangeGaussReduction_Comprehensive(t *testing.T) {
	w := &Workspace{}

	testCases := []struct {
		name string
		rows Mat
	}{
		{
			name: "Identity basis",
			rows: Mat{
				Vec{big.NewInt(1), big.NewInt(0)},
				Vec{big.NewInt(0), big.NewInt(1)},
			},
		},
		{
			name: "Orthogonal equal length",
			rows: Mat{
				Vec{big.NewInt(1), big.NewInt(1)},
				Vec{big.NewInt(-1), big.NewInt(1)},
			},
		},
		{
			name: "Skewed basis",
			rows: Mat{
				Vec{big.NewInt(6), big.NewInt(4)},
				Vec{big.NewInt(5), big.NewInt(5)},
			},
		},
		{
			name: "Large numbers",
			rows: Mat{
				Vec{big.NewInt(1010), big.NewInt(816077)},
				Vec{big.NewInt(0), big.NewInt(1022118)},
			},
		},
		{
			name: "Negative coordinates",
			rows: Mat{
				Vec{big.NewInt(-3), big.NewInt(2)},
				Vec{big.NewInt(1), big.NewInt(4)},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			origBasis := &Basis{
				rows: Mat{
					Vec{new(big.Int).Set(tc.rows[0][0]), new(big.Int).Set(tc.rows[0][1])},
					Vec{new(big.Int).Set(tc.rows[1][0]), new(big.Int).Set(tc.rows[1][1])},
				},
			}

			origDet := new(big.Int)
			w.DetGram(origDet, origBasis)
			fmt.Printf("origDet = %d\n", origDet)

			b := &Basis{
				rows: Mat{
					Vec{new(big.Int).Set(tc.rows[0][0]), new(big.Int).Set(tc.rows[0][1])},
					Vec{new(big.Int).Set(tc.rows[1][0]), new(big.Int).Set(tc.rows[1][1])},
				},
			}

			red, err := w.LagrangeGaussReduction(b, false)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			result := red.Basis

			newDet := new(big.Int)
			w.DetGram(newDet, result)

			absOrigDet := new(big.Int).Abs(origDet)
			absNewDet := new(big.Int).Abs(newDet)

			if absOrigDet.Cmp(absNewDet) != 0 {
				t.Errorf("determinant changed: original |DetGram| = %v, new |DetGram| = %v",
					absOrigDet, absNewDet)
			}

			norm1 := w.NormSquared(new(big.Int), result.rows[0])
			norm2 := w.NormSquared(new(big.Int), result.rows[1])

			if norm1.Cmp(norm2) > 0 {
				t.Errorf("length condition failed: ||b1||^2 = %v > ||b2||^2 = %v",
					norm1, norm2)
			}

			dot := w.Dot(new(big.Int), result.rows[0], result.rows[1])
			twoDot := new(big.Int).Mul(dot, big.NewInt(2))
			if twoDot.Cmp(norm1) > 0 {
				t.Errorf("size condition failed: 2*|dot| = %v > ||b1||^2 = %v",
					twoDot, norm1)
			}

			red2, err := w.LagrangeGaussReduction(result, false)
			if err != nil {
				t.Fatalf("error on second reduction: %v", err)
			}
			result2 := red2.Basis

			for i := range result.rows {
				for j := range result.rows[i] {
					if result.rows[i][j].Cmp(result2.rows[i][j]) != 0 {
						t.Errorf("basis not stable under reduction: result[%d][%d] = %v, result2[%d][%d] = %v",
							i, j, result.rows[i][j], i, j, result2.rows[i][j])
					}
				}
			}
		})
	}
}

func TestWorkspace_LagrangeGaussReduction_ShortestVector(t *testing.T) {
	w := &Workspace{}

	b := &Basis{
		rows: Mat{
			Vec{big.NewInt(6), big.NewInt(4)},
			Vec{big.NewInt(5), big.NewInt(5)},
		},
	}

	red, err := w.LagrangeGaussReduction(b, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result := red.Basis

	coeffRange := []int{-2, -1, 0, 1, 2}
	minNorm := w.NormSquared(new(big.Int), result.rows[0])

	for _, a := range coeffRange {
		for _, c := range coeffRange {
			if a == 0 && c == 0 {
				continue
			}

			v := Vec{
				new(big.Int).Add(
					new(big.Int).Mul(big.NewInt(int64(a)), result.rows[0][0]),
					new(big.Int).Mul(big.NewInt(int64(c)), result.rows[1][0]),
				),
				new(big.Int).Add(
					new(big.Int).Mul(big.NewInt(int64(a)), result.rows[0][1]),
					new(big.Int).Mul(big.NewInt(int64(c)), result.rows[1][1]),
				),
			}

			norm := w.NormSquared(new(big.Int), v)
			if norm.Cmp(minNorm) < 0 {
				t.Errorf("found vector shorter than b1: %v with norm %v < %v",
					v, norm, minNorm)
			}
		}
	}
}

func TestWorkspace_LagrangeGaussReduction_Determinant(t *testing.T) {
	w := &Workspace{}

	tests := []struct {
		name string
		rows Mat
	}{
		{
			name: "Standard basis",
			rows: Mat{
				Vec{big.NewInt(1), big.NewInt(0)},
				Vec{big.NewInt(0), big.NewInt(1)},
			},
		},
		{
			name: "Large determinant",
			rows: Mat{
				Vec{big.NewInt(123), big.NewInt(456)},
				Vec{big.NewInt(789), big.NewInt(101)},
			},
		},
		{
			name: "Already reduced",
			rows: Mat{
				Vec{big.NewInt(2), big.NewInt(1)},
				Vec{big.NewInt(1), big.NewInt(2)},
			},
		},
		{
			name: "3D orthogonal",
			rows: Mat{
				Vec{big.NewInt(1), big.NewInt(1), big.NewInt(1)},
				Vec{big.NewInt(1), big.NewInt(-1), big.NewInt(0)},
			},
		},
		{
			name: "4D skewed",
			rows: Mat{
				Vec{big.NewInt(2), big.NewInt(3), big.NewInt(5), big.NewInt(7)},
				Vec{big.NewInt(11), big.NewInt(13), big.NewInt(17), big.NewInt(19)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origBasis := &Basis{
				rows: Mat{
					Vec{new(big.Int).Set(tt.rows[0][0]), new(big.Int).Set(tt.rows[0][1])},
					Vec{new(big.Int).Set(tt.rows[1][0]), new(big.Int).Set(tt.rows[1][1])},
				},
			}
			origDet := new(big.Int)
			w.DetGram(origDet, origBasis)

			b := &Basis{
				rows: Mat{
					Vec{new(big.Int).Set(tt.rows[0][0]), new(big.Int).Set(tt.rows[0][1])},
					Vec{new(big.Int).Set(tt.rows[1][0]), new(big.Int).Set(tt.rows[1][1])},
				},
			}
			red, err := w.LagrangeGaussReduction(b, false)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			result := red.Basis

			newDet := new(big.Int)
			w.DetGram(newDet, result)

			absOrigDet := new(big.Int).Abs(origDet)
			absNewDet := new(big.Int).Abs(newDet)

			if absOrigDet.Cmp(absNewDet) != 0 {
				t.Errorf("determinant not preserved: |%v| != |%v|", origDet, newDet)
			}

			if origDet.Sign() != 0 {
				transformationDet := new(big.Int).Div(newDet, origDet)
				absTransDet := new(big.Int).Abs(transformationDet)
				if absTransDet.Cmp(big.NewInt(1)) != 0 {
					t.Errorf("transformation determinant is %v, should be ±1", transformationDet)
				}
			}
		})
	}
}

func TestWorkspace_DetGram_InvalidInputs(t *testing.T) {
	w := &Workspace{}

	testCases := []struct {
		name string
		b    *Basis
	}{
		{
			name: "zero rows",
			b:    &Basis{rows: Mat{}},
		},
		{
			name: "one row",
			b: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(2)},
				},
			},
		},
		{
			name: "three rows",
			b: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(0)},
					Vec{big.NewInt(0), big.NewInt(1)},
					Vec{big.NewInt(1), big.NewInt(1)},
				},
			},
		},
		{
			name: "rows of different lengths",
			b: &Basis{
				rows: Mat{
					Vec{big.NewInt(1), big.NewInt(2)},
					Vec{big.NewInt(3), big.NewInt(4), big.NewInt(5)},
				},
			},
		},
		{
			name: "first row empty",
			b: &Basis{
				rows: Mat{
					Vec{},
					Vec{big.NewInt(1), big.NewInt(2)},
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dummy := new(big.Int).SetInt64(42)
			originalDummy := new(big.Int).Set(dummy)

			result := w.DetGram(dummy, tc.b)

			if result != nil {
				t.Errorf("expected nil, got %v", result)
			}

			if dummy.Cmp(originalDummy) != 0 {
				t.Errorf("DetGram modified the input big.Int: got %v, want %v", dummy, originalDummy)
			}
		})
	}
}

func TestWorkspace_LagrangeGaussReduction_Errors(t *testing.T) {
	w := &Workspace{}

	t.Run("wrong number of rows", func(t *testing.T) {
		b := &Basis{rows: Mat{}}
		_, err := w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "basis should have only 2 vectors, got 0" {
			t.Errorf("expected error for 0 rows, got %v", err)
		}
		b = &Basis{rows: Mat{Vec{big.NewInt(1), big.NewInt(0)}}}
		_, err = w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "basis should have only 2 vectors, got 1" {
			t.Errorf("expected error for 1 row, got %v", err)
		}
		b = &Basis{rows: Mat{
			Vec{big.NewInt(1), big.NewInt(0)},
			Vec{big.NewInt(0), big.NewInt(1)},
			Vec{big.NewInt(1), big.NewInt(1)},
		}}
		_, err = w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "basis should have only 2 vectors, got 3" {
			t.Errorf("expected error for 3 rows, got %v", err)
		}
	})

	t.Run("zero vector", func(t *testing.T) {
		b := &Basis{rows: Mat{
			Vec{big.NewInt(0), big.NewInt(0)},
			Vec{big.NewInt(0), big.NewInt(0)},
		}}
		_, err := w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "both vectors should not be zero vectors" {
			t.Errorf("expected error for both zero, got %v", err)
		}
		b = &Basis{rows: Mat{
			Vec{big.NewInt(0), big.NewInt(0)},
			Vec{big.NewInt(1), big.NewInt(2)},
		}}
		_, err = w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "both vectors should not be zero vectors" {
			t.Errorf("expected error for first zero, got %v", err)
		}
		b = &Basis{rows: Mat{
			Vec{big.NewInt(3), big.NewInt(4)},
			Vec{big.NewInt(0), big.NewInt(0)},
		}}
		_, err = w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "both vectors should not be zero vectors" {
			t.Errorf("expected error for second zero, got %v", err)
		}
	})

	t.Run("reduction to zero", func(t *testing.T) {
		b := &Basis{rows: Mat{
			Vec{big.NewInt(1), big.NewInt(0)},
			Vec{big.NewInt(2), big.NewInt(0)},
		}}
		_, err := w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "vector was reduced to zero" {
			t.Errorf("expected reduction to zero error, got %v", err)
		}

		b = &Basis{rows: Mat{
			Vec{big.NewInt(1), big.NewInt(1)},
			Vec{big.NewInt(2), big.NewInt(2)},
		}}
		_, err = w.LagrangeGaussReduction(b, false)
		if err == nil || err.Error() != "vector was reduced to zero" {
			t.Errorf("expected reduction to zero error, got %v", err)
		}
	})
}

func TestWorkspace_LagrangeGaussReduction_U(t *testing.T) {
	w := &Workspace{}

	orig := &Basis{
		rows: Mat{
			Vec{big.NewInt(6), big.NewInt(4)},
			Vec{big.NewInt(5), big.NewInt(5)},
		},
	}

	origCopy := &Basis{
		rows: Mat{
			Vec{new(big.Int).Set(orig.rows[0][0]), new(big.Int).Set(orig.rows[0][1])},
			Vec{new(big.Int).Set(orig.rows[1][0]), new(big.Int).Set(orig.rows[1][1])},
		},
	}

	red, err := w.LagrangeGaussReduction(orig, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(red.U) != 2 || len(red.U[0]) != 2 || len(red.U[1]) != 2 {
		t.Fatalf("U has wrong dimensions: %v", red.U)
	}

	for i := 0; i < 2; i++ {
		expected := Vec{
			new(big.Int).Add(
				new(big.Int).Mul(red.U[i][0], origCopy.rows[0][0]),
				new(big.Int).Mul(red.U[i][1], origCopy.rows[1][0]),
			),
			new(big.Int).Add(
				new(big.Int).Mul(red.U[i][0], origCopy.rows[0][1]),
				new(big.Int).Mul(red.U[i][1], origCopy.rows[1][1]),
			),
		}
		if red.Basis.rows[i][0].Cmp(expected[0]) != 0 ||
			red.Basis.rows[i][1].Cmp(expected[1]) != 0 {
			t.Errorf("row %d mismatch: got %v, want %v", i, red.Basis.rows[i], expected)
		}
	}

	detU := new(big.Int).Sub(
		new(big.Int).Mul(red.U[0][0], red.U[1][1]),
		new(big.Int).Mul(red.U[0][1], red.U[1][0]),
	)
	absDet := new(big.Int).Abs(detU)
	if absDet.Cmp(big.NewInt(1)) != 0 {
		t.Errorf("det(U) = %v, want ±1", detU)
	}

	orig2 := &Basis{
		rows: Mat{
			Vec{big.NewInt(6), big.NewInt(4)},
			Vec{big.NewInt(5), big.NewInt(5)},
		},
	}
	red2, err := w.LagrangeGaussReduction(orig2, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(red2.U) != 0 {
		t.Errorf("U should be empty when shouldGetU=false, got %v", red2.U)
	}
}

func TestNewBasis(t *testing.T) {
	t.Run("valid deep copy", func(t *testing.T) {
		original := Mat{
			Vec{big.NewInt(1), big.NewInt(2)},
			Vec{big.NewInt(3), big.NewInt(4)},
		}
		basis, err := NewBasis(original)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		for i := range original {
			for j := range original[i] {
				if basis.rows[i][j].Cmp(original[i][j]) != 0 {
					t.Errorf("value mismatch at [%d][%d]: got %v, want %v",
						i, j, basis.rows[i][j], original[i][j])
				}
			}
		}

		original[0][0].SetInt64(999)
		if basis.rows[0][0].Cmp(big.NewInt(1)) != 0 {
			t.Error("original modification affected basis")
		}
		basis.rows[0][0].SetInt64(777)
		if original[0][0].Cmp(big.NewInt(999)) != 0 {
			t.Error("basis modification affected original")
		}
	})

	t.Run("nil entries preserved", func(t *testing.T) {
		original := Mat{
			Vec{nil, big.NewInt(2)},
			Vec{big.NewInt(3), nil},
		}
		basis, err := NewBasis(original)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if basis.rows[0][0] != nil {
			t.Error("expected nil entry, got non-nil")
		}
		if basis.rows[1][1] != nil {
			t.Error("expected nil entry, got non-nil")
		}
		if basis.rows[0][1].Cmp(big.NewInt(2)) != 0 {
			t.Errorf("expected 2, got %v", basis.rows[0][1])
		}
		if basis.rows[1][0].Cmp(big.NewInt(3)) != 0 {
			t.Errorf("expected 3, got %v", basis.rows[1][0])
		}
		original[0][1].SetInt64(42)
		if basis.rows[0][1].Cmp(big.NewInt(2)) != 0 {
			t.Error("deep copy failed for nil row")
		}
	})

	t.Run("empty matrix returns error", func(t *testing.T) {
		_, err := NewBasis(Mat{})
		if err == nil {
			t.Fatal("expected error for empty matrix, got nil")
		}
		if err.Error() != "basis should not be empty" {
			t.Errorf("wrong error message: %q", err.Error())
		}
	})

	t.Run("row with zero length", func(t *testing.T) {
		original := Mat{
			Vec{},
			Vec{big.NewInt(1), big.NewInt(2)},
		}
		basis, err := NewBasis(original)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(basis.rows) != 2 {
			t.Fatalf("expected 2 rows, got %d", len(basis.rows))
		}
		if len(basis.rows[0]) != 0 {
			t.Errorf("expected empty first row, got length %d", len(basis.rows[0]))
		}
		if len(basis.rows[1]) != 2 {
			t.Errorf("expected second row length 2, got %d", len(basis.rows[1]))
		}
	})
}
