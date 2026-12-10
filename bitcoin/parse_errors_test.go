package bitcoin_test

import (
	"testing"

	"github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/address/v2/bech32"
	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bitcoin"
)

// These boundary tests catch dropped dependency errors and malformed witness acceptance.
func TestParse_DependencyErrors(t *testing.T) {
	t.Parallel()

	t.Run("base58 checksum", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.Parse("1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNb")
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
		require.ErrorIs(t, err, address.ErrChecksumMismatch)
	})

	t.Run("bech32 checksum", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.Parse("bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t5")
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
		var checksum bech32.ErrInvalidChecksum
		require.ErrorAs(t, err, &checksum)
	})
}

func TestParse_MalformedWitness(t *testing.T) {
	t.Parallel()

	// Literal BIP-173/350 vectors also used by address/v2 v2.0.0, plus a mainnet
	// output address: a valid bech32m v1 string whose 20-byte program is not
	// P2WPKH, which address/v2 v2.0.1 decodes as one.
	tests := map[string]string{
		"v0 with bech32m":         "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kemeawh",
		"v1 with bech32":          "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqh2y7hd",
		"short program":           "bc1pw5dgrnzv",
		"excess padding":          "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7v07qwwzcrf",
		"v1 with 20-byte program": "bc1prhrpyykhxswnn6dc3rjg7mk0t0gms0e7fknprp",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := bitcoin.Parse(input)
			require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
		})
	}
}
