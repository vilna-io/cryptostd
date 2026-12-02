package bip_test

import (
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bip"
)

// Test vectors generated from the mnemonic:
// "emotion obscure repair never crowd drink point engine orient target mother pottery cage scrub bid"
//
// Covers:
//   - BIP44 (P2PKH)
//   - BIP49 (P2SH-P2WPKH)
//   - BIP84 (P2WPKH bech32)
//
// For both external (change=0) and internal (change=1) branches.
func TestBitcoinMainnet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		xpub     string // Account-level XPUB / YPUB / ZPUB
		method   func(pub *btcec.PublicKey) (string, error)
		expected []string // First 3 derived addresses: index 0,1,2
	}{
		{
			name:   "BIP44 External (P2PKH)",
			xpub:   "xpub6F8jckSd9X3PoUPaNBzE28dgDi6aGHSLbco2JVg8T3KobGDzt9rneDX14pmySwBBr8TvPcJkPUntP67eBpYdMPfQms5y9LERWjHbqEkATqN",
			method: bip.BitcoinMainnet.LegacyP2PKH,
			expected: []string{
				"17PWvGYGj6jg2i5DDLUr74C6CzL8ewQXJL",
				"1E56zTAMtPnXCfh7ezLeTJkopSNnntj8bH",
				"14utfFNvbetwQAmzKKbZQemTsE2JskY28j",
			},
		},
		{
			name:   "BIP44 Internal (P2PKH)",
			xpub:   "xpub6F8jckSd9X3Pqaopo45Dai5PVbJuTUW5TpjpzMZjwpVY7Xb3GCRKVhS29VtNNEEdGY2E5Ls3nNPGqBZZ8K1vvcEAnoCCZJ5iyceVmV6KcR5",
			method: bip.BitcoinMainnet.LegacyP2PKH,
			expected: []string{
				"16PsMCEfPisYwJ9fn4zLjS9dGryDm7tjQ2",
				"19pLAbZv4kS994v7qcowXjmW2yxCJj9fHa",
				"16SGaGRSq6x7brLybWEBXGYJbD77B9TW5w",
			},
		},
		{
			name:   "BIP49 External (P2SH-P2WPKH)",
			xpub:   "ypub6a3s8Aiy9kuY3Jc9TihdcAmBJnsXFfqt84ExVWasuzbQdpmsEN2aBRQxkuchEii3amfYdx7VQsWdrZvDEe9kU11g7GtMKAk1HFE2XTLfXCi",
			method: bip.BitcoinMainnet.NestedSegWitP2SH,
			expected: []string{
				"3L2M2fcsdMrPo2UWorhKYKAwTmGpTjAxS5",
				"3HWbufY7pR1r9eY2MXCdpiDVD8kiXp8GGb",
				"387AEirnYQGyqyPRHSzU6CFhtL7r43Nz1B",
			},
		},
		{
			name:   "BIP49 Internal (P2SH-P2WPKH)",
			xpub:   "ypub6a3s8Aiy9kuY573DnUJMa3sEvVRih6wDJ5ecBsZ3n9Nc6NqryCiKB9b244FaFLL57mts5qnacuSRbKz1srPMckEekW3pJUhgBLqG7KCXxNw",
			method: bip.BitcoinMainnet.NestedSegWitP2SH,
			expected: []string{
				"3CFRQy4h2SFz8k2p9NwjkNG1frk1EzNNJ2",
				"3ExaLVG5waefwuPkcrAeHuHUR7cdWGQtgR",
				"3BigH43tdTM6vN3x9Bg5N84ANcnwArxCkb",
			},
		},
		{
			name:   "BIP84 External (P2WPKH bech32)",
			xpub:   "zpub6tK5baWUKGYNJ4iv6m9z8hXjey9rwjnvMUGC4UUEENPEur5CKjes189ipzzw1Jvi9hbmd9WJwZzz1mj8cjEgKw18WhPeGJaCWGGNpy8YisG",
			method: bip.BitcoinMainnet.NativeSegWitP2WPKH,
			expected: []string{
				"bc1qzcz55lmmhfv78872plmdnmmkgnqr97vrq2rk5j",
				"bc1qu7hc3ljgplv3kuylhgjxq3tf0qs0u0shhqvhs0",
				"bc1qffpq97y5tp5u3sphhp6lv6nejw9nsdkcs8wdtx",
			},
		},
		{
			name:   "BIP84 Internal (P2WPKH bech32)",
			xpub:   "zpub6tK5baWUKGYNMRSmvcBn8FND3rcnppYPC32qZfhzmHu1bAjPcBtLH2x2Npzq4ierbfKRMJgaZhhKqUNHV9rZWa5nKezxsKfeo4HtnremEzP",
			method: bip.BitcoinMainnet.NativeSegWitP2WPKH,
			expected: []string{
				"bc1q0frr60al6vnxmmwxjq4qys0p3366kvf9fa24j6",
				"bc1qv4lnzrance0u0xe6r9zepxcxtaqpy4jja3jz0j",
				"bc1qu945rjmz0jct9lsrxdvyhgraxjp00eckzjfh78",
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

// Test vectors generated from the mnemonic:
// "emotion obscure repair never crowd drink point engine orient target mother pottery cage scrub bid"
//
// This suite validates:
//   - BIP44  (P2PKH)
//   - BIP49  (P2SH-P2WPKH)
//   - BIP84  (P2WPKH bech32)
//
// All addresses belong to Bitcoin Testnet (BIP32 version bytes: tpub/upub/vpub),
// and include both branches:
//   - change = 0  (external / receive)
//   - change = 1  (internal / change)
func TestBitcoinTestnet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		xpub     string // Account-level XPUB / YPUB / ZPUB
		method   func(pub *btcec.PublicKey) (string, error)
		expected []string // First 3 derived addresses: index 0,1,2
	}{
		{
			name:   "Testnet BIP44 External (P2PKH)",
			xpub:   "tpubDFPZv9BFkNUa5SMwBpVspcwqWyevDqGcSsHM85T8FydxaLPB31dPUcYEYeNSsPHoD14gYuAr7cKNW6RXykmJVnL1t3MZmqMnngSc5iwdhj1",
			method: bip.BitcoinTestnet.LegacyP2PKH,
			expected: []string{
				"mpfikszy1yNWafQ9TwiH3tn2pW9ZXLbkUy",
				"mouGq1fjQLNekg3hnQJzmogRoY41d4JAMH",
				"mkcN2qHRKLFFobdJZBW9dpDSmkAtW5vDGi",
			},
		},
		{
			name:   "Testnet BIP44 Internal (P2PKH)",
			xpub:   "tpubDFPZv9BFkNUa8TaeMcAjocsA9FsW2YCn8TedepX8U3jRU67DpW76KDnn91DfNP1wNRgiGeedHc8JtiFYfwYLGx5BEbm18fePuWSSdqXPL1h",
			method: bip.BitcoinTestnet.LegacyP2PKH,
			expected: []string{
				"n33XMaBpZ37yg1tYELMJzzmyjwH2xAFvmK",
				"mmpUG8qQeoJLdXaxupLytcNaKKkB1dqAEX",
				"mtysWZt5JWM3RJQUPX8HKFkrejZg2oDUxe",
			},
		},
		{
			name:   "Testnet BIP49 External (P2SH-P2WPKH)",
			xpub:   "upub5FxMD7gwkaQAW5iQZsjPN3rrCpv8kNSTMb6P1to8oppLCo757LXDh5mzN3A1dDfMUfJSWdn9k1AMdAu7KN12Wes6oT7UVAFa6ETgCxtwFBW",
			method: bip.BitcoinTestnet.NestedSegWitP2SH,
			expected: []string{
				"2NFcwj2B8PjwQqiY2pDVjnFppWSx83EnnVm",
				"2NE36V6SgZ4VpkbVeAhGnb4Bm8w2g5ZThJB",
				"2NACgv9SGTdApxJENbdWQ6KhN18nRQUXdNF",
			},
		},
		{
			name:   "Testnet BIP49 Internal (P2SH-P2WPKH)",
			xpub:   "upub5FxMD7gwkaQAWXo8PT1eDmxYMvbDSaWmpyZzsHZJzwYxAM1nzzQfTaSny9wvZRzA5nVAUga7KnU35jJ6JphNexvnR8H8RJP8mwUxvoqzoxw",
			method: bip.BitcoinTestnet.NestedSegWitP2SH,
			expected: []string{
				"2NE2LxuzEDB15XjF8o2cP1Sj6p4KMG1cL3F",
				"2NEA1wtvydTm2eBer4Uuf32uoEtyUcHW9qz",
				"2MzscYFrJYkyZ5hUi61A3ByaDcHiCFP2JBx",
			},
		},
		{
			name:   "Testnet BIP84 External (P2WPKH bech32)",
			xpub:   "vpub5bbmAkNEE4zooQiM9U29mXEbh8BFCwxDF8MP5NLK4fjP2xZ8uvPgNnjrsA1zWeEaQ3ttWjXHHDJnvu4m53S9DqTBs8zYHNzz3epMnnfe4iT",
			method: bip.BitcoinTestnet.NativeSegWitP2WPKH,
			expected: []string{
				"tb1qd845kag38kwjmy43qs3n2ljkexgd39c5t97rzk",
				"tb1qex9kn8u9k2k5jvyfgk8cp94d4l2my7tdukcf3j",
				"tb1qau5td7uelyp2wkcwrhx3vex2za5grdxwfqhpk5",
			},
		},
		{
			name:   "Testnet BIP84 Internal (P2WPKH bech32)",
			xpub:   "vpub5bbmAkNEE4zoqnnKtKK5JcXR6GYFzCRgByy5JKhfB9qQfji35MWXA4M77xkwGFhCT5dxRQkVZG2AEZS7WBVwY9A7rFrpbso9dh2Stch8wyi",
			method: bip.BitcoinTestnet.NativeSegWitP2WPKH,
			expected: []string{
				"tb1qn3rv63jy65vwhf7kuxrtykva0gaynunwul878d",
				"tb1q8dwdtl2yxetnkx6nyp2su59n3euzpu6xjpx9ku",
				"tb1q8zzz5y7jr2ap3yjlxg2qvwke2yta7xwujxcfy7",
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
