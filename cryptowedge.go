package cryptowedge

import (
	"errors"
	"math/big"

	"github.com/dhunkin/cryptowedge/internal/ratios"
)

var (
	one  = big.NewInt(1)
	two  = big.NewInt(2)
	four = big.NewInt(4)
)

var ErrNotVulnerable = errors.New("wiener: key not vulnerable to Wiener's attack")

// Wiener attempts to recover the RSA private exponent from the public key
// (N, e) using Wiener's attack.
//
// It walks the convergents of the continued fraction of e/N, and for each
// candidate reconstructs phi(N), solves  the quadratic x^2 - (N-phi+1)x + N = 0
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
