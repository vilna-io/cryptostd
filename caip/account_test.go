package caip_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/caip"
)

func TestNewAccountID(t *testing.T) {
	t.Parallel()

	t.Run("valid accounts", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			chainID caip.ChainID
			address string
		}{
			{
				name:    "ethereum account",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "0xab5801a7d398351b8be11c439e05c5b3259aec9b",
			},
			{
				name:    "ethereum uppercase address",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "0xAB5801A7D398351B8BE11C439E05C5B3259AEC9B",
			},
			{
				name:    "cosmos account",
				chainID: caip.ChainID{Namespace: "cosmos", Reference: "cosmoshub-4"},
				address: "cosmos1t2uflqwqe0fsj0shcfkrvpukewcw40yjj6hdc0",
			},
			{
				name:    "bitcoin account",
				chainID: caip.ChainID{Namespace: "bip122", Reference: "000000000019d6689c085ae165831e93"},
				address: "128Lkh3S7CkDTBZ8W7BbpsN3YYizJMp8p6",
			},
			{
				name:    "polkadot account",
				chainID: caip.ChainID{Namespace: "polkadot", Reference: "b0a8d493285c2df73290dfb7e61f870f"},
				address: "5hmuyxw9xdgbpptgypokw4thfyoe3ryenebr381z9iaegmfy",
			},
			{
				name:    "max length address",
				chainID: caip.ChainID{Namespace: "test", Reference: "test"},
				address: "12345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				accountID, err := caip.NewAccountID(tt.chainID, tt.address)
				require.NoError(t, err)
				require.Equal(t, tt.chainID, accountID.ChainID)
				require.Equal(t, tt.address, accountID.Address)
			})
		}
	})

	t.Run("invalid chain", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			chainID caip.ChainID
			address string
		}{
			{
				name:    "empty namespace",
				chainID: caip.ChainID{Namespace: "", Reference: "1"},
				address: "0xaddress",
			},
			{
				name:    "invalid namespace",
				chainID: caip.ChainID{Namespace: "INVALID", Reference: "1"},
				address: "0xaddress",
			},
			{
				name:    "empty reference",
				chainID: caip.ChainID{Namespace: "eip155", Reference: ""},
				address: "0xaddress",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.NewAccountID(tt.chainID, tt.address)
				require.Error(t, err)
			})
		}
	})

	t.Run("invalid address", func(t *testing.T) {
		t.Parallel()

		validChain := caip.ChainID{Namespace: "eip155", Reference: "1"}

		tests := []struct {
			name    string
			address string
		}{
			{
				name:    "empty address",
				address: "",
			},
			{
				name:    "address too long",
				address: "123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789",
			},
			{
				name:    "invalid characters",
				address: "0xaddress!@#$",
			},
			{
				name:    "spaces in address",
				address: "0xaddress with spaces",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.NewAccountID(validChain, tt.address)
				require.Error(t, err)
			})
		}
	})
}

func TestParseAccountID(t *testing.T) {
	t.Parallel()

	t.Run("valid formats", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name          string
			input         string
			wantNamespace string
			wantReference string
			wantAddress   string
		}{
			{
				name:          "ethereum account",
				input:         "eip155:1:0xab5801a7d398351b8be11c439e05c5b3259aec9b",
				wantNamespace: "eip155",
				wantReference: "1",
				wantAddress:   "0xab5801a7d398351b8be11c439e05c5b3259aec9b",
			},
			{
				name:          "cosmos account",
				input:         "cosmos:cosmoshub-4:cosmos1t2uflqwqe0fsj0shcfkrvpukewcw40yjj6hdc0",
				wantNamespace: "cosmos",
				wantReference: "cosmoshub-4",
				wantAddress:   "cosmos1t2uflqwqe0fsj0shcfkrvpukewcw40yjj6hdc0",
			},
			{
				name:          "bitcoin account",
				input:         "bip122:000000000019d6689c085ae165831e93:128Lkh3S7CkDTBZ8W7BbpsN3YYizJMp8p6",
				wantNamespace: "bip122",
				wantReference: "000000000019d6689c085ae165831e93",
				wantAddress:   "128Lkh3S7CkDTBZ8W7BbpsN3YYizJMp8p6",
			},
			{
				name:          "address with special chars",
				input:         "test:ref:address-with.special%chars",
				wantNamespace: "test",
				wantReference: "ref",
				wantAddress:   "address-with.special%chars",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				accountID, err := caip.ParseAccountID(tt.input)
				require.NoError(t, err)
				require.Equal(t, tt.wantNamespace, accountID.ChainID.Namespace)
				require.Equal(t, tt.wantReference, accountID.ChainID.Reference)
				require.Equal(t, tt.wantAddress, accountID.Address)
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
				name:  "missing separators",
				input: "eip1551address",
			},
			{
				name:  "empty string",
				input: "",
			},
			{
				name:  "only chain id",
				input: "eip155:1",
			},
			{
				name:  "missing address",
				input: "eip155:1:",
			},
			{
				name:  "only namespace",
				input: "eip155",
			},
			{
				name:  "only separators",
				input: "::",
			},
			{
				name:  "invalid chain namespace",
				input: "INVALID:1:0xaddress",
			},
			{
				name:  "too many separators",
				input: "eip155:1:0xaddress:extra",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := caip.ParseAccountID(tt.input)
				require.Error(t, err)
			})
		}
	})
}

func TestAccountID_Validate(t *testing.T) {
	t.Parallel()

	t.Run("valid account IDs", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			chainID caip.ChainID
			address string
		}{
			{
				name:    "ethereum account",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "0xab5801a7d398351b8be11c439e05c5b3259aec9b",
			},
			{
				name:    "address with allowed special chars",
				chainID: caip.ChainID{Namespace: "test", Reference: "test"},
				address: "address-with.dots%and-dashes",
			},
			{
				name:    "single char address",
				chainID: caip.ChainID{Namespace: "test", Reference: "test"},
				address: "a",
			},
			{
				name:    "numeric address",
				chainID: caip.ChainID{Namespace: "test", Reference: "test"},
				address: "1234567890",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				accountID := caip.AccountID{
					ChainID: tt.chainID,
					Address: tt.address,
				}
				err := accountID.Validate()
				require.NoError(t, err)
			})
		}
	})

	t.Run("invalid account IDs", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			chainID caip.ChainID
			address string
		}{
			{
				name:    "invalid chain namespace",
				chainID: caip.ChainID{Namespace: "ab", Reference: "1"},
				address: "0xaddress",
			},
			{
				name:    "empty address",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "",
			},
			{
				name:    "address with spaces",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "address with spaces",
			},
			{
				name:    "address with invalid chars",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "address@invalid!",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				accountID := caip.AccountID{
					ChainID: tt.chainID,
					Address: tt.address,
				}
				err := accountID.Validate()
				require.Error(t, err)
			})
		}
	})
}

func TestAccountID_String(t *testing.T) {
	t.Parallel()

	t.Run("format output", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			chainID caip.ChainID
			address string
			want    string
		}{
			{
				name:    "ethereum account",
				chainID: caip.ChainID{Namespace: "eip155", Reference: "1"},
				address: "0xab5801a7d398351b8be11c439e05c5b3259aec9b",
				want:    "eip155:1:0xab5801a7d398351b8be11c439e05c5b3259aec9b",
			},
			{
				name:    "cosmos account",
				chainID: caip.ChainID{Namespace: "cosmos", Reference: "cosmoshub-4"},
				address: "cosmos1t2uflqwqe0fsj0shcfkrvpukewcw40yjj6hdc0",
				want:    "cosmos:cosmoshub-4:cosmos1t2uflqwqe0fsj0shcfkrvpukewcw40yjj6hdc0",
			},
			{
				name:    "bitcoin account",
				chainID: caip.ChainID{Namespace: "bip122", Reference: "000000000019d6689c085ae165831e93"},
				address: "128Lkh3S7CkDTBZ8W7BbpsN3YYizJMp8p6",
				want:    "bip122:000000000019d6689c085ae165831e93:128Lkh3S7CkDTBZ8W7BbpsN3YYizJMp8p6",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				accountID := caip.AccountID{
					ChainID: tt.chainID,
					Address: tt.address,
				}
				result := accountID.String()
				require.Equal(t, tt.want, result)
			})
		}
	})
}

func TestIsValidAccountID(t *testing.T) {
	t.Parallel()

	t.Run("validation", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			input string
			valid bool
		}{
			{
				name:  "valid ethereum account",
				input: "eip155:1:0xab5801a7d398351b8be11c439e05c5b3259aec9b",
				valid: true,
			},
			{
				name:  "valid cosmos account",
				input: "cosmos:cosmoshub-4:cosmos1t2uflqwqe0fsj0shcfkrvpukewcw40yjj6hdc0",
				valid: true,
			},
			{
				name:  "valid bitcoin account",
				input: "bip122:000000000019d6689c085ae165831e93:128Lkh3S7CkDTBZ8W7BbpsN3YYizJMp8p6",
				valid: true,
			},
			{
				name:  "missing address",
				input: "eip155:1",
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
				name:  "invalid namespace",
				input: "INVALID:1:0xaddress",
				valid: false,
			},
			{
				name:  "empty address part",
				input: "eip155:1:",
				valid: false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				result := caip.IsValidAccountID(tt.input)
				require.Equal(t, tt.valid, result)
			})
		}
	})
}
