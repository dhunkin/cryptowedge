package ratios

import "math/big"

func BuildChainRatios(a, b *big.Rat) []*big.Int {
	ratios := []*big.Int{}

	aNum := a.Num()
	aDen := a.Denom()
	bNum := b.Num()
	bDen := b.Denom()

	ad := new(big.Int).Mul(aNum, bDen)
	bd := new(big.Int).Mul(bNum, aDen)

	for {
		q := new(big.Int)
		r := new(big.Int)
		q.DivMod(ad, bd, r)
		ratios = append(ratios, q)

		if r.Sign() == 0 {
			break
		} else {
			ad, bd = bd, r
		}
	}

	return ratios
}

func TransformChainRatios(ratios []*big.Int) ([]*big.Int, []*big.Int) {
	p := []*big.Int{big.NewInt(0), big.NewInt(1)}
	q := []*big.Int{big.NewInt(1), big.NewInt(0)}

	for idx, a := range ratios {
		i := idx + 2
		p = append(p, new(big.Int).Add(new(big.Int).Mul(a, p[i-1]), p[i-2]))
		q = append(q, new(big.Int).Add(new(big.Int).Mul(a, q[i-1]), q[i-2]))
	}

	return p, q
}
