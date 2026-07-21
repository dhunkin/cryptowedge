package lattices

import (
	"fmt"
	"math/big"
)

type Vec []*big.Int
type Mat []Vec

type Workspace struct {
	t big.Int
	a big.Int
	b big.Int
	c big.Int
}

type Basis struct {
	rows Mat
}

type Reduction struct {
	Basis *Basis
	U     Mat
}

var negOne = big.NewInt(-1)
var zero = big.NewInt(0)
var one = big.NewInt(1)
var two = big.NewInt(2)

func NewBasis(m Mat) (*Basis, error) {
	if len(m) == 0 {
		return nil, fmt.Errorf("basis should not be empty")
	}

	retM := make(Mat, len(m))

	for i, v := range m {
		retB := make(Vec, len(v))

		for j, e := range v {
			if e != nil {
				retB[j] = new(big.Int).Set(e)
			} else {
				retB[j] = nil
			}
		}

		retM[i] = retB
	}

	return &Basis{rows: retM}, nil
}

func (w *Workspace) Dot(z *big.Int, a, b Vec) *big.Int {
	z.SetInt64(0)

	for i, item := range a {
		w.t.Mul(item, b[i])
		z.Add(z, &w.t)
	}

	return z
}

func (w *Workspace) NormSquared(z *big.Int, v Vec) *big.Int {
	return w.Dot(z, v, v)
}

func (w *Workspace) SubMul(res Vec, s *big.Int, v Vec) Vec {
	if s.Cmp(zero) == 0 {
		return res
	}

	if s.Cmp(one) == 0 {
		for i, item := range res {
			item.Sub(item, v[i])
		}
	} else if s.Cmp(negOne) == 0 {
		for i, item := range res {
			item.Add(item, v[i])
		}
	} else {
		for i, item := range res {
			w.t.Mul(s, v[i])
			item.Sub(item, &w.t)
		}
	}

	return res
}

func (m Mat) SwapRows(i1, i2 int) {
	m[i1], m[i2] = m[i2], m[i1]
}

func (b *Basis) Swap(i1, i2 int) {
	b.rows.SwapRows(i1, i2)
}

func (w *Workspace) DetGram(z *big.Int, b *Basis) *big.Int {
	if len(b.rows) != 2 || len(b.rows[0]) != len(b.rows[1]) {
		return nil
	}

	w.NormSquared(&w.a, b.rows[0])
	w.NormSquared(&w.b, b.rows[1])
	z.Mul(&w.a, &w.b)

	w.Dot(&w.c, b.rows[0], b.rows[1])
	w.a.Mul(&w.c, &w.c)
	return z.Sub(z, &w.a)
}

func (w *Workspace) LagrangeGaussReduction(b *Basis, shouldGetU bool) (*Reduction, error) {
	if len(b.rows) != 2 {
		return nil, fmt.Errorf("basis should have only 2 vectors, got %d", len(b.rows))
	}

	U := Mat{}

	if shouldGetU {
		U = Mat{
			Vec{big.NewInt(1), big.NewInt(0)},
			Vec{big.NewInt(0), big.NewInt(1)},
		}
	}

	b1b2 := big.NewInt(0)
	m := big.NewInt(0)

	B1 := w.NormSquared(new(big.Int), b.rows[0])
	B2 := w.NormSquared(new(big.Int), b.rows[1])

	if B1.Sign() == 0 || B2.Sign() == 0 {
		return nil, fmt.Errorf("both vectors should not be zero vectors")
	}

	if B1.Cmp(B2) > 0 {
		b.Swap(0, 1)
		if shouldGetU {
			U.SwapRows(0, 1)
		}
		B1.Set(B2)
	}

	for {
		w.Dot(b1b2, b.rows[0], b.rows[1])
		b1b2.Mul(b1b2, two)
		b1b2.Add(b1b2, B1)

		m.Mul(B1, two)
		m.Div(b1b2, m)

		w.SubMul(b.rows[1], m, b.rows[0])
		if shouldGetU {
			w.SubMul(U[1], m, U[0])
		}
		w.NormSquared(B2, b.rows[1])
		if B2.Sign() == 0 {
			return nil, fmt.Errorf("vector was reduced to zero")
		}

		if B2.Cmp(B1) >= 0 {
			break
		}

		b.Swap(0, 1)
		if shouldGetU {
			U.SwapRows(0, 1)
		}
		B1.Set(B2)
	}

	return &Reduction{
		Basis: b,
		U:     U,
	}, nil
}
