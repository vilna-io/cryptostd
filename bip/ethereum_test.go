package bip_test

import (
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bip"
)

// TestEthereumMainnet tests Ethereum address generation from a fixed mnemonic.
// Mnemonic used for testing:
// "emotion obscure repair never crowd drink point engine orient target mother pottery cage scrub bid".
func TestEthereumMainnet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		xpub     string
		method   func(pub *btcec.PublicKey) (string, error)
		expected []string
	}{
		{
			name:   "BIP44",
			xpub:   "xpub6EcxfAYFqE6XB8HPHWtwsPJX98vhtb6BGDgpcfGVTqeJu8ToYAeFPQkM6jcmNopcy6zLr3e6Cw4qeyvx7zT7EetJ2jkZmhsYWgrGUA9hy99",
			method: bip.Ethereum,
			expected: []string{
				"0xdE1adF5bfBf872E914D5acba773EFE7552beaE81",
				"0xaD7346c24B907AD12d7eeFC9FF7987Af761ddB15",
				"0x31B5B6e2295300FF428EcEE7D4Ed805C814260De",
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
