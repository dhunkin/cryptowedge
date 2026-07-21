// Package cryptowedge provides implementations of classical attacks against
// RSA and related public-key cryptosystems.
//
// The package is intended for security research, CTF challenges, and
// educational use: each attack targets a specific weakness (small private
// exponent, small public exponent, shared factors, and so on) and recovers
// key material or plaintext when that weakness is present.
//
// # Attacks
//
// Wiener implements Wiener's attack, recovering the private exponent of RSA
// keys with a small d (roughly d < N^(1/4)/3).
//
// WienerLat implements a lattice-based variant of Wiener's attack, using
// Lagrange-Gauss lattice reduction to recover the private exponent under
// the same small-d condition.
//
// # Usage
//
// These functions succeed only when the targeted weakness is present; against
// securely generated keys they report failure rather than recovering anything.
// Use them only against systems you are authorized to test.
package cryptowedge
