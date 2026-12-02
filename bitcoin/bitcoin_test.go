package bitcoin_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bitcoin"
)

func TestParse(t *testing.T) {
	t.Parallel()

	t.Run("valid mainnet addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",                             // P2PKH
			"3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy",                             // P2SH
			"bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",                     // P2WPKH
			"bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0", // P2TR
		}

		for _, s := range testCases {
			_, err := bitcoin.Parse(s)
			require.NoError(t, err, s)
		}
	})

	t.Run("invalid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"invalid",
			"",
			"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		}

		for _, s := range testCases {
			_, err := bitcoin.Parse(s)
			require.ErrorIs(t, err, bitcoin.ErrInvalidAddress, s)
		}
	})
}

func TestAddress_String_RoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []string{
		"1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",                             // P2PKH
		"3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy",                             // P2SH
		"bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",                     // P2WPKH
		"tb1qscgw6au06rn5u9lu6hrzdjat08ek65cv3n2gv5",                     // testnet P2WPKH
		"bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0", // P2TR mainnet
		"tb1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vq47zagq", // P2TR testnet
	}

	for _, original := range testCases {
		t.Run(original, func(t *testing.T) {
			t.Parallel()

			addr, err := bitcoin.Parse(original)
			require.NoError(t, err)

			require.Equal(t, original, addr.String())
		})
	}
}

func TestAddress_Payload_Length(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		addr   string
		wantN  int
		wantF  bitcoin.Format
		wantNW bitcoin.Network
	}{
		{
			name:   "mainnet P2PKH",
			addr:   "17i3tNaNWXVG6a3HqB6BiidYHozpmPjrff",
			wantN:  20,
			wantF:  bitcoin.P2PKH,
			wantNW: bitcoin.Mainnet,
		},
		{
			name:   "mainnet P2SH",
			addr:   "38Q4ov4p4RoeBjjixGkn9LzUSLHYQ55C2b",
			wantN:  20,
			wantF:  bitcoin.P2SH,
			wantNW: bitcoin.Mainnet,
		},
		{
			name:   "mainnet P2WPKH",
			addr:   "bc1qscgw6au06rn5u9lu6hrzdjat08ek65cvm43mh8",
			wantN:  20,
			wantF:  bitcoin.P2WPKH,
			wantNW: bitcoin.Mainnet,
		},
		{
			name:   "mainnet P2WSH",
			addr:   "bc1qvhu3557twysq2ldn6dut6rmaj3qk04p60h9l79wk4lzgy0ca8mfsnffz65",
			wantN:  32,
			wantF:  bitcoin.P2WSH,
			wantNW: bitcoin.Mainnet,
		},
		{
			name:   "testnet P2PKH",
			addr:   "mnE1BRfMKYvWsgWuYk4ZYdqs9obXkU7W4o",
			wantN:  20,
			wantF:  bitcoin.P2PKH,
			wantNW: bitcoin.Testnet,
		},
		{
			name:   "testnet P2SH",
			addr:   "2MyxGsezqftJzPXNGdQNemHyjegViA5eHjd",
			wantN:  20,
			wantF:  bitcoin.P2SH,
			wantNW: bitcoin.Testnet,
		},
		{
			name:   "testnet P2WPKH",
			addr:   "tb1qscgw6au06rn5u9lu6hrzdjat08ek65cv3n2gv5",
			wantN:  20,
			wantF:  bitcoin.P2WPKH,
			wantNW: bitcoin.Testnet,
		},
		{
			name:   "testnet P2WSH",
			addr:   "tb1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3q0sl5k7",
			wantN:  32,
			wantF:  bitcoin.P2WSH,
			wantNW: bitcoin.Testnet,
		},
		{
			name:   "mainnet P2TR",
			addr:   "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0",
			wantN:  32,
			wantF:  bitcoin.P2TR,
			wantNW: bitcoin.Mainnet,
		},
		{
			name:   "testnet P2TR",
			addr:   "tb1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vq47zagq",
			wantN:  32,
			wantF:  bitcoin.P2TR,
			wantNW: bitcoin.Testnet,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a, err := bitcoin.Parse(tc.addr)
			require.NoError(t, err, "failed to parse: %s", tc.addr)

			require.Equal(t, tc.wantNW, a.Network())
			require.Equal(t, tc.wantF, a.Format())

			p := a.Payload()
			require.NotNil(t, p)
			require.Len(t, p, tc.wantN)

			// Ensure PayloadCopy returns correct length and is a copy.
			cp := a.PayloadCopy()
			require.Len(t, cp, tc.wantN)
			if tc.wantN > 0 {
				cp[0] ^= 0xFF
				p2 := a.Payload()
				require.NotEqual(t, cp[0], p2[0], "PayloadCopy must not alias Payload")
			}
		})
	}
}

func TestFromPayload_RoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
	}{
		{name: "mainnet P2PKH", input: "17i3tNaNWXVG6a3HqB6BiidYHozpmPjrff"},
		{name: "mainnet P2SH", input: "38Q4ov4p4RoeBjjixGkn9LzUSLHYQ55C2b"},
		{name: "mainnet P2WPKH", input: "bc1qscgw6au06rn5u9lu6hrzdjat08ek65cvm43mh8"},
		{name: "mainnet P2WSH", input: "bc1qvhu3557twysq2ldn6dut6rmaj3qk04p60h9l79wk4lzgy0ca8mfsnffz65"},
		{name: "testnet P2WPKH", input: "tb1qscgw6au06rn5u9lu6hrzdjat08ek65cv3n2gv5"},
		{name: "testnet P2WSH", input: "tb1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3q0sl5k7"},
		{name: "mainnet P2TR", input: "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0"},
		{name: "testnet P2TR", input: "tb1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vq47zagq"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			parsed, err := bitcoin.Parse(tc.input)
			require.NoError(t, err)

			payload := parsed.Payload()

			rebuilt, err := bitcoin.FromPayload(parsed.Network(), parsed.Format(), payload)
			require.NoError(t, err)

			require.Equal(t, tc.input, rebuilt.String())
		})
	}
}

func TestFromPayload_Invalid(t *testing.T) {
	t.Parallel()

	t.Run("invalid payload length", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.FromPayload(bitcoin.Mainnet, bitcoin.P2PKH, make([]byte, 21))
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)

		_, err = bitcoin.FromPayload(bitcoin.Mainnet, bitcoin.P2WSH, make([]byte, 31))
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
	})

	t.Run("invalid format", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.FromPayload(bitcoin.Mainnet, bitcoin.Format(255), make([]byte, 20))
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
	})
}

func TestFromPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("P2PKH mainnet", func(t *testing.T) {
		t.Parallel()

		addr, err := bitcoin.FromPublicKey(
			bitcoin.Mainnet,
			bitcoin.P2PKH,
			"029d2a083ba7a7178ffbe02474ee34a62e158bbd76fb70e1edc3c604cb5ff66aa4",
		)
		require.NoError(t, err)
		require.Equal(t, "1Kg3FZ6Rxv6jRBwdRuwS9uFVt1zfmEr872", addr.String())
	})

	t.Run("P2SH mainnet", func(t *testing.T) {
		t.Parallel()

		addr, err := bitcoin.FromPublicKey(
			bitcoin.Mainnet,
			bitcoin.P2SH,
			"0337afab32352907ce9ea429d497b93ee97926ed41749a035118bdb83ad6ae0793",
		)
		require.NoError(t, err)
		require.Equal(t, "37TYBx1n59Zwq814DebwqemVkTHChunfiu", addr.String())
	})

	t.Run("P2WPKH mainnet", func(t *testing.T) {
		t.Parallel()

		addr, err := bitcoin.FromPublicKey(
			bitcoin.Mainnet,
			bitcoin.P2WPKH,
			"029d2a083ba7a7178ffbe02474ee34a62e158bbd76fb70e1edc3c604cb5ff66aa4",
		)
		require.NoError(t, err)
		require.NotEmpty(t, addr.String())
	})

	t.Run("invalid key returns error", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.FromPublicKey(bitcoin.Mainnet, bitcoin.P2PKH, "invalid")
		require.ErrorIs(t, err, bitcoin.ErrInvalidPublicKey)
	})

	t.Run("P2WSH returns error", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.FromPublicKey(
			bitcoin.Mainnet,
			bitcoin.P2WSH,
			"029d2a083ba7a7178ffbe02474ee34a62e158bbd76fb70e1edc3c604cb5ff66aa4",
		)
		require.ErrorIs(t, err, bitcoin.ErrInvalidPublicKey)
	})

	t.Run("P2TR mainnet (BIP-86 key-path spend)", func(t *testing.T) {
		t.Parallel()

		addr, err := bitcoin.FromPublicKey(
			bitcoin.Mainnet,
			bitcoin.P2TR,
			"029d2a083ba7a7178ffbe02474ee34a62e158bbd76fb70e1edc3c604cb5ff66aa4",
		)
		require.NoError(t, err)
		// P2TR address derived via ComputeTaprootKeyNoScript (BIP-86).
		require.NotEmpty(t, addr.String())
		require.Equal(t, bitcoin.P2TR, addr.Format())
		require.Len(t, addr.Payload(), 32) //nolint:mnd
	})
}

// Known address → scriptPubKey vectors from BIP-173 / BIP-350 / Satoshi's
// genesis address. Every UTXO of an address has the same scriptPubKey, so
// the contract is purely deterministic and worth pinning to canonical bytes.
func TestAddress_ScriptPubKey(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		address string
		want    string
	}{
		{
			name:    "P2PKH (Satoshi mainnet)",
			address: "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",
			want:    "76a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac",
		},
		{
			name:    "P2WPKH (BIP-173 mainnet)",
			address: "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
			want:    "0014751e76e8199196d454941c45d1b3a323f1433bd6",
		},
		{
			name:    "P2WSH (BIP-173 mainnet)",
			address: "bc1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3qccfmv3",
			want:    "00201863143c14c5166804bd19203356da136c985678cd4d27a1b8c6329604903262",
		},
		{
			name:    "P2TR (BIP-350 mainnet)",
			address: "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0",
			want:    "512079be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			addr, err := bitcoin.Parse(tc.address)
			require.NoError(t, err)

			script, err := addr.ScriptPubKey()
			require.NoError(t, err)
			require.Equal(t, tc.want, hex.EncodeToString(script))
		})
	}
}

// TestParse_NetworkOfPrefix pins two properties of prefix routing that the
// address book underneath (btcutil) does not enforce on its own: an address
// must belong to the network its prefix routed it to, and bech32 in upper
// case is the same address as in lower case (BIP-173 allows either, never
// mixed).
func TestParse_NetworkOfPrefix(t *testing.T) {
	t.Parallel()

	t.Run("regtest bech32 is refused under mainnet routing", func(t *testing.T) {
		t.Parallel()

		// P2WPKH of the BIP-173 key with the bcrt HRP: it decodes as segwit
		// and starts with 'b', but it is nobody's mainnet address.
		_, err := bitcoin.Parse("bcrt1qw508d6qejxtdg4y5r3zarvary0c5xw7kygt080")
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
	})

	t.Run("upper-case bech32 parses to the same address", func(t *testing.T) {
		t.Parallel()

		cases := map[string]string{
			"BC1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4": "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
			"TB1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KXPJZSX": "tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx",
		}

		for upper, lower := range cases {
			fromUpper, err := bitcoin.Parse(upper)
			require.NoError(t, err, upper)

			fromLower, err := bitcoin.Parse(lower)
			require.NoError(t, err, lower)

			require.Equal(t, fromLower, fromUpper, upper)
			require.Equal(t, lower, fromUpper.String(), upper)
		}
	})

	t.Run("mixed-case bech32 stays refused", func(t *testing.T) {
		t.Parallel()

		_, err := bitcoin.Parse("bc1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4")
		require.ErrorIs(t, err, bitcoin.ErrInvalidAddress)
	})
}
