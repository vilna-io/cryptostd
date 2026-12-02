package bip_test

import (
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bip"
)

// TestTron tests Tron address generation from a fixed account xpub.
// Mnemonic used for testing (for reference):
// "emotion obscure repair never crowd drink point engine orient target mother pottery cage scrub bid".
func TestTron(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		xpub     string
		method   func(pub *btcec.PublicKey) (string, error)
		expected []string
	}{
		{
			name:   "BIP44",
			xpub:   "xpub6EtUeHjkjQMKFRXG9yJKWGDChPwopNZGS1tVpnRmLU8ERsu3QBu4Zsww9gRt9SCvwTZ3Ug6K4dwWyfjMX7Aytn5bCTeq4hXz58DLrodgTkx",
			method: bip.Tron,
			expected: []string{
				"TN4dMxJWaydeHPY4PouPiAbFavXY9DmHs8",
				"TTFtQ4SANAjyU6bNfQAN5YuHAtoPuK88ZH",
				"TQSk2kvLb1VefxWQA3SiBhkc2MiqFwW7zz",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			xpub, err := hdkeychain.NewKeyFromString(tt.xpub)
			require.NoError(t, err)

			for i, expectedAddr := range tt.expected {
				key, err := xpub.Derive(uint32(i))
				require.NoError(t, err)

				pubKey, err := key.ECPubKey()
				require.NoError(t, err)

				addr, err := tt.method(pubKey)
				require.NoError(t, err)
				require.Equal(t, expectedAddr, addr)
			}
		})
	}
}
