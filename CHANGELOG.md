# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] – 2026-07-21

### Added
- `WienerLat`: a lattice‑based variant of Wiener’s attack that uses
  Lagrange‑Gauss reduction to recover the private exponent `d` under the
  same small‑`d` condition (`d < N^(1/4)/3`). It has the same signature
  and behaviour as `Wiener`.

## [0.1.0] – 2026-07-15

### Added
- Initial release with `Wiener` – the classical continued‑fraction attack
  against RSA keys with a small private exponent.
- `ErrNotVulnerable` sentinel error returned when the attack does not find
  a valid key.
- Basic documentation and usage examples.