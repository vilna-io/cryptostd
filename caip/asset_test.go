package caip_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/caip"
)

func TestNewAsset(t *testing.T) {
	t.Parallel()

	t.Run("valid assets", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			chainID   caip.ChainID
			namespace string
			reference string
			tokenID   string
		}{
			{
				name:      "ERC-20 token",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc20",
				reference: "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				tokenID:   "",
			},
			{
				name:      "ERC-721 NFT with token ID",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc721",
				reference: "0x06012c8cf97bead5deae237070f9587f8e7a266d",
				tokenID:   "771769",
			},
			{
				name:      "ERC-1155 multi token",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "137"},
				namespace: "erc1155",
				reference: "0x76be3b62873462d2142405439777e971754e8e77",
				tokenID:   "10248",
			},
			{
				name:      "native Ether",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "slip44",
				reference: "60",
				tokenID:   "",
			},
			{
				name:      "native ATOM",
				chainID:   caip.ChainID{Namespace: "cosmos", Reference: "cosmoshub-4"},
				namespace: "slip44",
				reference: "118",
				tokenID:   "",
			},
			{
				name:      "SPL token",
				chainID:   caip.ChainID{Namespace: "solana", Reference: "mainnet"},
				namespace: "spl",
				reference: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
				tokenID:   "",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset, err := caip.NewAsset(tt.chainID, tt.namespace, tt.reference, tt.tokenID)
				require.NoError(t, err)
				require.Equal(t, tt.chainID, asset.ChainID)
				require.Equal(t, tt.namespace, asset.Namespace)
				require.Equal(t, tt.reference, asset.Reference)
				require.Equal(t, tt.tokenID, asset.TokenID)
			})
		}
	})

	t.Run("invalid chain", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			chainID   caip.ChainID
			namespace string
			reference string
		}{
			{
				name:      "empty namespace",
				chainID:   caip.ChainID{Namespace: "", Reference: "1"},
				namespace: "erc20",
				reference: "0xcontract",
			},
			{
				name:      "invalid namespace",
				chainID:   caip.ChainID{Namespace: "INVALID", Reference: "1"},
				namespace: "erc20",
				reference: "0xcontract",
			},
			{
				name:      "empty reference",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: ""},
				namespace: "erc20",
				reference: "0xcontract",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.NewAsset(tt.chainID, tt.namespace, tt.reference, "")
				require.Error(t, err)
			})
		}
	})

	t.Run("invalid asset namespace", func(t *testing.T) {
		t.Parallel()

		validChain := caip.ChainID{Namespace: "eip155", Reference: "1"}

		tests := []struct {
			name      string
			namespace string
			reference string
		}{
			{
				name:      "empty namespace",
				namespace: "",
				reference: "0xcontract",
			},
			{
				name:      "namespace too short",
				namespace: "ab",
				reference: "0xcontract",
			},
			{
				name:      "namespace too long",
				namespace: "abcdefghi",
				reference: "0xcontract",
			},
			{
				name:      "namespace with uppercase",
				namespace: "ERC20",
				reference: "0xcontract",
			},
			{
				name:      "namespace with invalid chars",
				namespace: "erc_20",
				reference: "0xcontract",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.NewAsset(validChain, tt.namespace, tt.reference, "")
				require.Error(t, err)
			})
		}
	})

	t.Run("invalid reference", func(t *testing.T) {
		t.Parallel()

		validChain := caip.ChainID{Namespace: "eip155", Reference: "1"}

		tests := []struct {
			name      string
			namespace string
			reference string
		}{
			{
				name:      "empty reference",
				namespace: "erc20",
				reference: "",
			},
			{
				name:      "reference too long",
				namespace: "erc20",
				reference: "123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789",
			},
			{
				name:      "reference with invalid chars",
				namespace: "erc20",
				reference: "contract@invalid!",
			},
			{
				name:      "reference with spaces",
				namespace: "erc20",
				reference: "contract with spaces",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.NewAsset(validChain, tt.namespace, tt.reference, "")
				require.Error(t, err)
			})
		}
	})

	t.Run("invalid token ID", func(t *testing.T) {
		t.Parallel()

		validChain := caip.ChainID{Namespace: "eip155", Reference: "1"}

		tests := []struct {
			name    string
			tokenID string
		}{
			{
				name:    "token ID too long",
				tokenID: "1234567890123456789012345678901234567890123456789012345678901234567890123456789",
			},
			{
				name:    "token ID with invalid chars",
				tokenID: "token@invalid!",
			},
			{
				name:    "token ID with spaces",
				tokenID: "token with spaces",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.NewAsset(validChain, "erc721", "0xcontract", tt.tokenID)
				require.Error(t, err)
			})
		}
	})
}

func TestParseAsset(t *testing.T) {
	t.Parallel()

	t.Run("valid asset types", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name          string
			input         string
			wantNamespace string
			wantReference string
			wantTokenID   string
		}{
			{
				name:          "ERC-20 token",
				input:         "eip155:1/erc20:0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				wantNamespace: "erc20",
				wantReference: "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				wantTokenID:   "",
			},
			{
				name:          "native Ether",
				input:         "eip155:1/slip44:60",
				wantNamespace: "slip44",
				wantReference: "60",
				wantTokenID:   "",
			},
			{
				name:          "native ATOM",
				input:         "cosmos:cosmoshub-4/slip44:118",
				wantNamespace: "slip44",
				wantReference: "118",
				wantTokenID:   "",
			},
			{
				name:          "SPL token",
				input:         "solana:mainnet/spl:EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
				wantNamespace: "spl",
				wantReference: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
				wantTokenID:   "",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset, err := caip.ParseAsset(tt.input)
				require.NoError(t, err)
				require.Equal(t, tt.wantNamespace, asset.Namespace)
				require.Equal(t, tt.wantReference, asset.Reference)
				require.Equal(t, tt.wantTokenID, asset.TokenID)
			})
		}
	})

	t.Run("valid asset IDs", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name          string
			input         string
			wantNamespace string
			wantReference string
			wantTokenID   string
		}{
			{
				name:          "ERC-721 NFT",
				input:         "eip155:1/erc721:0x06012c8cf97bead5deae237070f9587f8e7a266d/771769",
				wantNamespace: "erc721",
				wantReference: "0x06012c8cf97bead5deae237070f9587f8e7a266d",
				wantTokenID:   "771769",
			},
			{
				name:          "ERC-1155 multi token",
				input:         "eip155:137/erc1155:0x76be3b62873462d2142405439777e971754e8e77/10248",
				wantNamespace: "erc1155",
				wantReference: "0x76be3b62873462d2142405439777e971754e8e77",
				wantTokenID:   "10248",
			},
			{
				name:          "token ID with special chars",
				input:         "test:test/nft:contract/token-123.456%78",
				wantNamespace: "nft",
				wantReference: "contract",
				wantTokenID:   "token-123.456%78",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset, err := caip.ParseAsset(tt.input)
				require.NoError(t, err)
				require.Equal(t, tt.wantNamespace, asset.Namespace)
				require.Equal(t, tt.wantReference, asset.Reference)
				require.Equal(t, tt.wantTokenID, asset.TokenID)
			})
		}
	})

	t.Run("invalid formats", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			input string
		}{
			{
				name:  "missing slash",
				input: "eip155:1erc20:0xcontract",
			},
			{
				name:  "empty string",
				input: "",
			},
			{
				name:  "only chain ID",
				input: "eip155:1",
			},
			{
				name:  "missing namespace:reference",
				input: "eip155:1/",
			},
			{
				name:  "missing colon in asset part",
				input: "eip155:1/erc20",
			},
			{
				name:  "invalid chain ID",
				input: "INVALID:1/erc20:0xcontract",
			},
			{
				name:  "invalid asset namespace",
				input: "eip155:1/ERC20:0xcontract",
			},
			{
				name:  "too many slashes",
				input: "eip155:1/erc20:0xcontract/123/extra",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.ParseAsset(tt.input)
				require.Error(t, err)
			})
		}
	})
}

func TestAsset_Validate(t *testing.T) {
	t.Parallel()

	t.Run("valid assets", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			chainID   caip.ChainID
			namespace string
			reference string
			tokenID   string
		}{
			{
				name:      "ERC-20 token",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc20",
				reference: "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				tokenID:   "",
			},
			{
				name:      "ERC-721 with token ID",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc721",
				reference: "0xcontract",
				tokenID:   "123456",
			},
			{
				name:      "native asset",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "slip44",
				reference: "60",
				tokenID:   "",
			},
			{
				name:      "reference with special chars",
				chainID:   caip.ChainID{Namespace: "test", Reference: "test"},
				namespace: "test",
				reference: "reference-with.dots%and-dashes",
				tokenID:   "",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					ChainID:   tt.chainID,
					Namespace: tt.namespace,
					Reference: tt.reference,
					TokenID:   tt.tokenID,
				}
				err := asset.Validate()
				require.NoError(t, err)
			})
		}
	})

	t.Run("invalid assets", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			chainID   caip.ChainID
			namespace string
			reference string
			tokenID   string
		}{
			{
				name:      "invalid chain namespace",
				chainID:   caip.ChainID{Namespace: "ab", Reference: "1"},
				namespace: "erc20",
				reference: "0xcontract",
				tokenID:   "",
			},
			{
				name:      "empty asset namespace",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "",
				reference: "0xcontract",
				tokenID:   "",
			},
			{
				name:      "invalid asset namespace",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "ERC20",
				reference: "0xcontract",
				tokenID:   "",
			},
			{
				name:      "empty reference",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc20",
				reference: "",
				tokenID:   "",
			},
			{
				name:      "invalid token ID",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc721",
				reference: "0xcontract",
				tokenID:   "token@invalid!",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					ChainID:   tt.chainID,
					Namespace: tt.namespace,
					Reference: tt.reference,
					TokenID:   tt.tokenID,
				}
				err := asset.Validate()
				require.Error(t, err)
			})
		}
	})
}

func TestAsset_String(t *testing.T) {
	t.Parallel()

	t.Run("format output", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			chainID   caip.ChainID
			namespace string
			reference string
			tokenID   string
			want      string
		}{
			{
				name:      "asset type",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc20",
				reference: "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				tokenID:   "",
				want:      "eip155:1/erc20:0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
			},
			{
				name:      "asset ID with token",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "erc721",
				reference: "0x06012c8cf97bead5deae237070f9587f8e7a266d",
				tokenID:   "771769",
				want:      "eip155:1/erc721:0x06012c8cf97bead5deae237070f9587f8e7a266d/771769",
			},
			{
				name:      "native asset",
				chainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
				namespace: "slip44",
				reference: "60",
				tokenID:   "",
				want:      "eip155:1/slip44:60",
			},
			{
				name:      "cosmos native",
				chainID:   caip.ChainID{Namespace: "cosmos", Reference: "cosmoshub-4"},
				namespace: "slip44",
				reference: "118",
				tokenID:   "",
				want:      "cosmos:cosmoshub-4/slip44:118",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					ChainID:   tt.chainID,
					Namespace: tt.namespace,
					Reference: tt.reference,
					TokenID:   tt.tokenID,
				}
				result := asset.String()
				require.Equal(t, tt.want, result)
			})
		}
	})
}

func TestAsset_IsAssetType(t *testing.T) {
	t.Parallel()

	t.Run("asset types", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			tokenID  string
			expected bool
		}{
			{
				name:     "no token ID",
				tokenID:  "",
				expected: true,
			},
			{
				name:     "with token ID",
				tokenID:  "123",
				expected: false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					ChainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
					Namespace: "erc721",
					Reference: "0xcontract",
					TokenID:   tt.tokenID,
				}
				result := asset.IsAssetType()
				require.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestAsset_IsAssetID(t *testing.T) {
	t.Parallel()

	t.Run("asset IDs", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			tokenID  string
			expected bool
		}{
			{
				name:     "no token ID",
				tokenID:  "",
				expected: false,
			},
			{
				name:     "with token ID",
				tokenID:  "123",
				expected: true,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					ChainID:   caip.ChainID{Namespace: "eip155", Reference: "1"},
					Namespace: "erc721",
					Reference: "0xcontract",
					TokenID:   tt.tokenID,
				}
				result := asset.IsAssetID()
				require.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestAsset_IsNative(t *testing.T) {
	t.Parallel()

	t.Run("native detection", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			namespace string
			expected  bool
		}{
			{
				name:      "slip44 namespace",
				namespace: "slip44",
				expected:  true,
			},
			{
				name:      "erc20 namespace",
				namespace: "erc20",
				expected:  false,
			},
			{
				name:      "erc721 namespace",
				namespace: "erc721",
				expected:  false,
			},
			{
				name:      "spl namespace",
				namespace: "spl",
				expected:  false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					ChainID:   caip.ChainID{Namespace: "test", Reference: "test"},
					Namespace: tt.namespace,
					Reference: "ref",
				}
				result := asset.IsNative()
				require.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestAsset_IsFungible(t *testing.T) {
	t.Parallel()

	t.Run("fungibility detection", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			namespace string
			tokenID   string
			expected  bool
		}{
			{
				name:      "erc20",
				namespace: "erc20",
				tokenID:   "",
				expected:  true,
			},
			{
				name:      "slip44",
				namespace: "slip44",
				tokenID:   "",
				expected:  true,
			},
			{
				name:      "spl",
				namespace: "spl",
				tokenID:   "",
				expected:  true,
			},
			{
				name:      "bep20",
				namespace: "bep20",
				tokenID:   "",
				expected:  true,
			},
			{
				name:      "tep74",
				namespace: "tep74",
				tokenID:   "",
				expected:  true,
			},
			{
				name:      "erc721",
				namespace: "erc721",
				tokenID:   "",
				expected:  false,
			},
			{
				name:      "erc1155 without token ID",
				namespace: "erc1155",
				tokenID:   "",
				expected:  false,
			},
			{
				name:      "erc1155 with token ID",
				namespace: "erc1155",
				tokenID:   "123",
				expected:  false,
			},
			{
				name:      "unknown namespace",
				namespace: "unknown",
				tokenID:   "",
				expected:  false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					Namespace: tt.namespace,
					Reference: "ref",
					TokenID:   tt.tokenID,
				}
				result := asset.IsFungible()
				require.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestAsset_IsNFT(t *testing.T) {
	t.Parallel()

	t.Run("NFT detection", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			namespace string
			tokenID   string
			expected  bool
		}{
			{
				name:      "erc721 without token ID",
				namespace: "erc721",
				tokenID:   "",
				expected:  true,
			},
			{
				name:      "erc721 with token ID",
				namespace: "erc721",
				tokenID:   "123",
				expected:  true,
			},
			{
				name:      "erc1155 with token ID",
				namespace: "erc1155",
				tokenID:   "123",
				expected:  true,
			},
			{
				name:      "erc1155 without token ID",
				namespace: "erc1155",
				tokenID:   "",
				expected:  false,
			},
			{
				name:      "erc20",
				namespace: "erc20",
				tokenID:   "",
				expected:  false,
			},
			{
				name:      "slip44",
				namespace: "slip44",
				tokenID:   "",
				expected:  false,
			},
			{
				name:      "unknown namespace",
				namespace: "unknown",
				tokenID:   "",
				expected:  false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				asset := caip.Asset{
					Namespace: tt.namespace,
					Reference: "ref",
					TokenID:   tt.tokenID,
				}
				result := asset.IsNFT()
				require.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestIsValidAssetType(t *testing.T) {
	t.Parallel()

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			input string
			valid bool
		}{
			{
				name:  "valid ERC-20",
				input: "eip155:1/erc20:0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				valid: true,
			},
			{
				name:  "valid native asset",
				input: "eip155:1/slip44:60",
				valid: true,
			},
			{
				name:  "valid cosmos native",
				input: "cosmos:cosmoshub-4/slip44:118",
				valid: true,
			},
			{
				name:  "has token ID",
				input: "eip155:1/erc721:0x06012c8cf97bead5deae237070f9587f8e7a266d/771769",
				valid: false,
			},
			{
				name:  "invalid format",
				input: "invalid",
				valid: false,
			},
			{
				name:  "empty string",
				input: "",
				valid: false,
			},
			{
				name:  "missing asset part",
				input: "eip155:1",
				valid: false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				result := caip.IsValidAssetType(tt.input)
				require.Equal(t, tt.valid, result)
			})
		}
	})
}

func TestIsValidAssetID(t *testing.T) {
	t.Parallel()

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			input string
			valid bool
		}{
			{
				name:  "valid ERC-721 NFT",
				input: "eip155:1/erc721:0x06012c8cf97bead5deae237070f9587f8e7a266d/771769",
				valid: true,
			},
			{
				name:  "valid ERC-1155",
				input: "eip155:137/erc1155:0x76be3b62873462d2142405439777e971754e8e77/10248",
				valid: true,
			},
			{
				name:  "no token ID",
				input: "eip155:1/erc20:0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
				valid: true,
			},
			{
				name:  "native asset",
				input: "eip155:1/slip44:60",
				valid: true,
			},
			{
				name:  "invalid format",
				input: "invalid",
				valid: false,
			},
			{
				name:  "empty string",
				input: "",
				valid: false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				result := caip.IsValidAssetID(tt.input)
				require.Equal(t, tt.valid, result)
			})
		}
	})
}
