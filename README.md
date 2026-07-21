# cryptowedge

[![Go Reference](https://pkg.go.dev/badge/github.com/dhunkin/cryptowedge.svg)](https://pkg.go.dev/github.com/dhunkin/cryptowedge)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Implementations of classical attacks against RSA and related public-key
cryptosystems, written in Go. Each attack targets a specific weakness and
recovers key material or plaintext when that weakness is present.

Intended for security research, CTF challenges, and educational use.

## Install

```bash
go get github.com/dhunkin/cryptowedge
```

Requires Go 1.22 or later.

## Attacks

| Attack   | Function  | Recovers when                                  |
| -------- | --------- | ---------------------------------------------- |
| Wiener   | `Wiener`  | The private exponent `d` is small (`d < N^(1/4)/3`) |
| WienerLat| `WienerLat` | The private exponent `d` is small (lattice‑based variant using Lagrange‑Gauss reduction) |

More attacks are planned; the table above lists what ships today.

## Usage

Wiener's attack recovers the private exponent from an RSA public key whose
private exponent is small relative to the modulus:

```go
package main

import (
	"fmt"
	"math/big"

	"github.com/dhunkin/cryptowedge"
)

func main() {
	// Public key (N, e) suspected of using a small private exponent.
	N, _ := new(big.Int).SetString("...", 10)
	e, _ := new(big.Int).SetString("...", 10)

	d, p, q, err := cryptowedge.Wiener(N, e)
	if err != nil {
		fmt.Println("key not vulnerable:", err)
		return
	}

	fmt.Printf("recovered d = %s\n", d)
	fmt.Printf("factored N  = %s * %s\n", p, q)

	// Decrypt a ciphertext c with the recovered exponent:
	//   m := new(big.Int).Exp(c, d, N)
}
```

The lattice‑based variant `WienerLat` works identically, with the same
signature and recovery conditions:

```go
d, p, q, err := cryptowedge.WienerLat(N, e)
```

On success both functions return the private exponent `d` and the two prime
factors `p` and `q` of `N`. When no small exponent is found — the usual case
for a securely generated key — they return `ErrNotVulnerable` and nil results.

## Scope and authorization

These functions succeed only when the targeted weakness is present; against
securely generated keys they report failure rather than recovering anything.

Use them only against systems you own or are explicitly authorized to test.
Running these attacks against systems you do not have permission to test may be
illegal.

## Documentation

Full API documentation is available on
[pkg.go.dev](https://pkg.go.dev/github.com/dhunkin/cryptowedge).

## License

Released under the [MIT License](LICENSE).