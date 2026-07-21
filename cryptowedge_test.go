package cryptowedge

import (
	"errors"
	"fmt"
	"math/big"
	"testing"
)

func TestWienerShort(t *testing.T) {
	N := big.NewInt(90581)
	e := big.NewInt(17993)
	c := big.NewInt(12345)

	d, _, _, err := Wiener(N, e)

	if err != nil {
		t.Fatal("Wiener errored", err)
	}

	expectedD := big.NewInt(5)
	expectedM := new(big.Int).SetInt64(45505)

	if d == nil {
		t.Fatal("Wiener returned nil")
	}

	if d.Cmp(expectedD) != 0 {
		t.Errorf("Wiener attack failed: expected d=%s, got d=%s",
			expectedD.String(), d.String())
	}

	M := new(big.Int).Exp(c, d, N)
	if M.Cmp(expectedM) != 0 {
		t.Errorf("Wiener attack failed: expected M=%s, got M=%s",
			expectedM.String(), M.String())
	}
}

func TestWienerBig(t *testing.T) {
	N, _ := new(big.Int).SetString("b8af3d3afb893a602de4afe2a29d7615075d1e570f8bad8ebbe9b5b9076594cf06b6e7b30905b6420e950043380ea746f0a14dae34469aa723e946e484a58bcd92d1039105871ffd63ffe64534b7d7f8d84b4a569723f7a833e6daf5e182d658655f739a4e37bd9f4a44aff6ca0255cda5313c3048f56eed5b21dc8d88bf5a8f8379eac83d8523e484fa6ae8dbcb239e65d3777829a6903d779cd2498b255fcf275e5f49471f35992435ee7cade98c8e82a8beb5ce1749349caa16759afc4e799edb12d299374d748a9e3c82e1cc983cdf9daec0a2739dadcc0982c1e7e492139cbff18c5d44529407edfd8e75743d2f51ce2b58573fea6fbd4fe25154b9964d", 16)
	e, _ := new(big.Int).SetString("9ab58dbc8049b574c361573955f08ea69f97ecf37400f9626d8f5ac55ca087165ce5e1f459ef6fa5f158cc8e75cb400a7473e89dd38922ead221b33bc33d6d716fb0e4e127b0fc18a197daf856a7062b49fba7a86e3a138956af04f481b7a7d481994aeebc2672e500f3f6d8c581268c2cfad4845158f79c2ef28f242f4fa8f6e573b8723a752d96169c9d885ada59cdeb6dbe932de86a019a7e8fc8aeb07748cfb272bd36d94fe83351252187c2e0bc58bb7a0a0af154b63397e6c68af4314601e29b07caed301b6831cf34caa579eb42a8c8bf69898d04b495174b5d7de0f20cf2b8fc55ed35c6ad157d3e7009f16d6b61786ee40583850e67af13e9d25be3", 16)
	c, _ := new(big.Int).SetString("a74561108420a0076f48f9007e5c4dd544ee9746efff614b8dd54c8bb6054c455168ab98d15fcb5b2e84af8ff27d757fd800e020ef635d10dfa8c739635d1ecacfb9000ed6c5a3e193bcd95bc2e194652026044357569f51494c434bef7279d9f57c9846043f40f207e9a90bdc78588dd6b0ff79bd33925560ff1ae02f5a3e5eedbf7dea266a0c579bc53df32cabad52a244b73d0ccc55cc5d1c3c1e13816c7e7157b5d056455960b6d8f1f9d0c35c3fe093368f529f81bf3908c031724beceae6529c30937458c08f3596ddc3c81a47ad52cd626e90c715f98ec554a2cddb34a47f66a480ba59d4565eae8e24c423f561b43b85f7910398f31187c7a04e47b3", 16)

	d, p, q, err := Wiener(N, e)
	fmt.Printf("d = %d\n", d)
	fmt.Printf("p = %d\n", p)
	fmt.Printf("q = %d\n", q)
	if err != nil {
		t.Fatal("Wiener errored", err)
	}

	expectedD, _ := new(big.Int).SetString("79434351637397000170240219617391501050474168352481334243649813782018808904459", 10)
	expectedM, _ := new(big.Int).SetString("129445976596022050476432668810952994672", 10)

	if d == nil {
		t.Fatal("Wiener returned nil")
	}

	if d.Cmp(expectedD) != 0 {
		t.Errorf("Wiener attack failed: expected d=%s, got d=%s",
			expectedD.String(), d.String())
	}

	M := new(big.Int).Exp(c, d, N)
	mPlain := string(M.Bytes())

	if M.Cmp(expectedM) != 0 {
		t.Errorf("Wiener attack failed: expected M=%s, got M=%s",
			string(expectedM.Bytes()), mPlain)
	}
}

func TestWienerErrors(t *testing.T) {
	tests := []struct {
		name         string
		N            *big.Int
		e            *big.Int
		hitContinues []string
		expectErr    bool
	}{
		{
			name:      "Error 1: k = 0",
			N:         big.NewInt(35),
			e:         big.NewInt(5),
			expectErr: true,
		},
		{
			name:      "Error 2: phi not divisible by k",
			N:         big.NewInt(77),
			e:         big.NewInt(7),
			expectErr: true,
		},
		{
			name:      "Error 3: D < 0",
			N:         big.NewInt(91),
			e:         big.NewInt(5),
			expectErr: true,
		},
		{
			name:      "Error 4: D not perfect square",
			N:         big.NewInt(143),
			e:         big.NewInt(7),
			expectErr: true,
		},
		{
			name:      "Error 5: p * q != N",
			N:         big.NewInt(221),
			e:         big.NewInt(11),
			expectErr: true,
		},
		{
			name:      "Error 6: no modular inverse",
			N:         big.NewInt(247),
			e:         big.NewInt(13),
			expectErr: true,
		},
		{
			name:      "Edge 1: N=4 (perfect square)",
			N:         big.NewInt(4),
			e:         big.NewInt(3),
			expectErr: true,
		},
		{
			name:      "Edge 2: e=1 (trivial)",
			N:         big.NewInt(77),
			e:         big.NewInt(1),
			expectErr: true,
		},
		{
			name:      "Edge 3: large numbers",
			N:         big.NewInt(0).Mul(big.NewInt(1009), big.NewInt(1013)),
			e:         big.NewInt(65537),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, p, q, err := Wiener(tt.N, tt.e)

			if tt.expectErr {
				if err == nil {
					t.Errorf("expected error but got success: d=%v, p=%v, q=%v", d, p, q)
				}
			} else {
				computedN := new(big.Int).Mul(p, q)
				if computedN.Cmp(tt.N) != 0 {
					t.Errorf("p*q = %v, expected %v", computedN, tt.N)
				}
			}
		})
	}
}

func TestWienerLat(t *testing.T) {
	bigN, _ := new(big.Int).SetString("b8af3d3afb893a602de4afe2a29d7615075d1e570f8bad8ebbe9b5b9076594cf06b6e7b30905b6420e950043380ea746f0a14dae34469aa723e946e484a58bcd92d1039105871ffd63ffe64534b7d7f8d84b4a569723f7a833e6daf5e182d658655f739a4e37bd9f4a44aff6ca0255cda5313c3048f56eed5b21dc8d88bf5a8f8379eac83d8523e484fa6ae8dbcb239e65d3777829a6903d779cd2498b255fcf275e5f49471f35992435ee7cade98c8e82a8beb5ce1749349caa16759afc4e799edb12d299374d748a9e3c82e1cc983cdf9daec0a2739dadcc0982c1e7e492139cbff18c5d44529407edfd8e75743d2f51ce2b58573fea6fbd4fe25154b9964d", 16)
	bige, _ := new(big.Int).SetString("9ab58dbc8049b574c361573955f08ea69f97ecf37400f9626d8f5ac55ca087165ce5e1f459ef6fa5f158cc8e75cb400a7473e89dd38922ead221b33bc33d6d716fb0e4e127b0fc18a197daf856a7062b49fba7a86e3a138956af04f481b7a7d481994aeebc2672e500f3f6d8c581268c2cfad4845158f79c2ef28f242f4fa8f6e573b8723a752d96169c9d885ada59cdeb6dbe932de86a019a7e8fc8aeb07748cfb272bd36d94fe83351252187c2e0bc58bb7a0a0af154b63397e6c68af4314601e29b07caed301b6831cf34caa579eb42a8c8bf69898d04b495174b5d7de0f20cf2b8fc55ed35c6ad157d3e7009f16d6b61786ee40583850e67af13e9d25be3", 16)

	tests := []struct {
		name            string
		N               *big.Int
		e               *big.Int
		expectedErrKind error
		expectErr       bool
	}{
		{
			name:      "N = 90581 and e = 17993",
			N:         big.NewInt(90581),
			e:         big.NewInt(17993),
			expectErr: false,
		},
		{
			name:      "N = 1022117 and e = 816077",
			N:         big.NewInt(1022117),
			e:         big.NewInt(816077),
			expectErr: false,
		},
		{
			name:      "Big N and e",
			N:         bigN,
			e:         bige,
			expectErr: false,
		},
		{
			name:            "Not vulnerable – N=15, e=7 (d=7, too large)",
			N:               big.NewInt(15),
			e:               big.NewInt(7),
			expectedErrKind: ErrNotVulnerable,
			expectErr:       true,
		},
		{
			name:            "Invalid N=0 – basis error (NewBasis fails)",
			N:               big.NewInt(0),
			e:               big.NewInt(3),
			expectedErrKind: ErrInvalidKey,
			expectErr:       true,
		},
		{
			name:            "Not vulnerable – N=35, e=5 (d=5, too large)",
			N:               big.NewInt(35),
			e:               big.NewInt(5),
			expectedErrKind: ErrNotVulnerable,
			expectErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, p, q, err := WienerLat(tt.N, tt.e)

			if tt.expectErr {
				if err == nil {
					t.Errorf("expected error but got success: d=%v, p=%v, q=%v", d, p, q)
				} else if !errors.Is(err, tt.expectedErrKind) {
					t.Errorf("expected %s, got %v", tt.expectedErrKind, err)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				} else {
					computedN := new(big.Int).Mul(p, q)
					if computedN.Cmp(tt.N) != 0 {
						t.Errorf("p*q = %v, expected %v", computedN, tt.N)
					}
				}
			}
		})
	}
}
