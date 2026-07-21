package cryptowedge

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/dhunkin/cryptowedge/internal/lattices"
	"github.com/dhunkin/cryptowedge/internal/ratios"
)

var (
	zero = big.NewInt(0)
	one  = big.NewInt(1)
	two  = big.NewInt(2)
	four = big.NewInt(4)
)

var (
	ErrNotVulnerable = errors.New("wiener: key not vulnerable to Wiener's attack")
	ErrInvalidKey    = errors.New("wiener: invalid public key")
)

// Wiener attempts to recover the RSA private exponent from the public key
// (N, e) using Wiener's attack.
//
// It walks the convergents of the continued fraction of e/N, and for each
// candidate reconstructs phi(N), solves the quadratic x^2 - (N-phi+1)x + N = 0
// for the prime factors, and verifies that they reconstruct N. On success it
// returns the private exponent d together with the factors p and q of N.
//
// The attack only works against keys with a small private exponent, roughly
// d < N^(1/4)/3. If no convergent yields a valid factorization - the usual
// case for a securely generated key - Wiener returns ErrNotVulnerable and the
// three *big.Int results are nil.
//
// N and e must be a well-formed RSA public key with N = p*q for distinct
// primes p and q; behavior is unspecified for other inputs.
func Wiener(N, e *big.Int) (d, p, q *big.Int, err error) {
	if N.Sign() == 0 {
		return nil, nil, nil, ErrInvalidKey
	}

	convergents := ratios.BuildChainRatios(new(big.Rat).SetInt(e), new(big.Rat).SetInt(N))
	ks, ds := ratios.TransformChainRatios(convergents)

	for i := range ks {
		k, dCand := ks[i], ds[i]

		if k.Sign() == 0 {
			continue
		}

		num := new(big.Int).Mul(e, dCand)
		num.Sub(num, one)
		phi, rem := new(big.Int).QuoRem(num, k, new(big.Int))
		if rem.Sign() != 0 {
			continue
		}

		b := new(big.Int).Sub(N, phi)
		b.Add(b, one)

		D := new(big.Int).Mul(b, b)
		D.Sub(D, new(big.Int).Mul(four, N))
		if D.Sign() < 0 {
			continue
		}

		sqrtD := new(big.Int).Sqrt(D)
		if new(big.Int).Mul(sqrtD, sqrtD).Cmp(D) != 0 {
			continue
		}

		pFactor := new(big.Int).Add(b, sqrtD)
		pFactor.Div(pFactor, two)
		qFactor := new(big.Int).Sub(b, sqrtD)
		qFactor.Div(qFactor, two)

		if new(big.Int).Mul(pFactor, qFactor).Cmp(N) != 0 {
			continue
		}

		dRecovered := new(big.Int).ModInverse(e, phi)
		if dRecovered == nil {
			continue
		}

		return dRecovered, pFactor, qFactor, nil
	}

	return nil, nil, nil, ErrNotVulnerable
}

// WienerLat attempts to recover the RSA private exponent from the public key
// (N, e) using a lattice‑based variant of Wiener’s attack.
//
// It constructs a 2‑dimensional lattice basis from the public key, reduces it
// using Lagrange‑Gauss reduction to obtain a short basis vector, and extracts the
// first reduced vector as the candidate for (d, -k), where k satisfies
// e*d - 1 = k * phi(N). It then reconstructs phi(N) by checking the divisibility
// of e*d - 1 by k, solves the quadratic
// x² - (N - phi + 1)x + N = 0 for the prime factors, and verifies that they
// reconstruct N. On success it returns the private exponent d together with the
// factors p and q of N.
//
// The attack works under the same condition as the classical Wiener attack: it
// succeeds when the private exponent d is sufficiently small, roughly
// d < N^(1/4) / 3. If the candidate vector does not yield a valid factorization
// – which is the usual case for a securely generated key – WienerLat returns
// ErrNotVulnerable and the three *big.Int results are nil.
//
// N and e must be a well‑formed RSA public key with N = p*q for distinct
// primes p and q; behavior is unspecified for other inputs.
func WienerLat(N, e *big.Int) (d, p, q *big.Int, err error) {
	if N.Sign() == 0 {
		return nil, nil, nil, ErrInvalidKey
	}

	sqrtN := new(big.Int).Sqrt(N)
	b, err := lattices.NewBasis(lattices.Mat{
		lattices.Vec{sqrtN, e},
		lattices.Vec{zero, new(big.Int).Add(N, one)},
	})

	if err != nil {
		return nil, nil, nil, fmt.Errorf("wiener: constructing lattice basis: %w", err)
	}

	w := &lattices.Workspace{}

	reduction, err := w.LagrangeGaussReduction(b, true)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("wiener: lattice reduction: %w", err)
	}

	if reduction.U[0][1].Sign() == 0 {
		return nil, nil, nil, ErrNotVulnerable
	}

	if reduction.U[0][0].Sign() < 0 {
		reduction.U[0][0].Neg(reduction.U[0][0])
		reduction.U[0][1].Neg(reduction.U[0][1])
	}

	d = new(big.Int).Set(reduction.U[0][0])
	k := new(big.Int).Set(reduction.U[0][1])
	k.Neg(k)

	phi := new(big.Int).Mul(e, d)
	phi.Sub(phi, one)
	phi, rem := phi.QuoRem(phi, k, new(big.Int))
	if rem.Sign() != 0 {
		return nil, nil, nil, ErrNotVulnerable
	}

	s := new(big.Int).Add(N, one)
	s.Sub(s, phi)

	D := new(big.Int).Mul(s, s)
	D.Sub(D, new(big.Int).Mul(four, N))
	if D.Sign() < 0 {
		return nil, nil, nil, ErrNotVulnerable
	}
	D.Sqrt(D)

	p = new(big.Int).Add(s, D)
	p.Div(p, two)

	q = new(big.Int).Sub(s, D)
	q.Div(q, two)

	if new(big.Int).Mul(p, q).Cmp(N) != 0 {
		return nil, nil, nil, ErrNotVulnerable
	}

	return d, p, q, nil
}
