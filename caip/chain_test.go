package caip_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/caip"
)

func TestNewChainID(t *testing.T) {
	t.Parallel()

	t.Run("creates valid chain ID", func(t *testing.T) {
		t.Parallel()

		chainID, err := caip.NewChainID("eip155", "1")
		require.NoError(t, err)
		require.Equal(t, "eip155", chainID.Namespace)
		require.Equal(t, "1", chainID.Reference)
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		t.Parallel()

		// Invalid namespace (too short)
		_, err := caip.NewChainID("ab", "1")
		require.Error(t, err)

		// Invalid reference (empty)
		_, err = caip.NewChainID("eip155", "")
		require.Error(t, err)
	})
}

func TestParseChainID(t *testing.T) {
	t.Parallel()

	t.Run("parses valid format", func(t *testing.T) {
		t.Parallel()

		chainID, err := caip.ParseChainID("eip155:1")
		require.NoError(t, err)
		require.Equal(t, "eip155", chainID.Namespace)
		require.Equal(t, "1", chainID.Reference)
	})

	t.Run("rejects invalid format", func(t *testing.T) {
		t.Parallel()

		// Missing separator
		_, err := caip.ParseChainID("eip1551")
		require.Error(t, err)

		// Empty string
		_, err = caip.ParseChainID("")
		require.Error(t, err)
	})
}

func TestChainID_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		namespace string
		reference string
		wantErr   bool
	}{
		// Valid namespaces: lowercase, numbers, hyphens (3-8 chars)
		{"valid eip155", "eip155", "1", false},
		{"valid with hyphen", "bip-122", "1", false},

		// Invalid namespaces
		{"namespace too short", "ab", "1", true},
		{"namespace too long", "abcdefghi", "1", true},
		{"namespace uppercase", "EIP155", "1", true},
		{"namespace underscore", "eip_155", "1", true},

		// Valid references: alphanumeric, hyphens, underscores (1-32 chars)
		{"valid reference with hyphen", "cosmos", "cosmoshub-4", false},
		{"valid reference with underscore", "test", "test_123", false},

		// Invalid references
		{"reference empty", "eip155", "", true},
		{"reference too long", "eip155", "123456789012345678901234567890123", true},
		{"reference special chars", "test", "test@123", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := caip.ChainID{
				Namespace: tt.namespace,
				Reference: tt.reference,
			}.Validate()

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestChainID_String(t *testing.T) {
	t.Parallel()

	chainID := caip.ChainID{
		Namespace: "eip155",
		Reference: "1",
	}
	require.Equal(t, "eip155:1", chainID.String())
}

func TestIsValidChainID(t *testing.T) {
	t.Parallel()

	// Valid formats
	require.True(t, caip.IsValidChainID("eip155:1"))
	require.True(t, caip.IsValidChainID("cosmos:cosmoshub-4"))
	require.True(t, caip.IsValidChainID("bip122:000000000019d6689c085ae165831e93"))

	// Invalid formats
	require.False(t, caip.IsValidChainID("invalid"))
	require.False(t, caip.IsValidChainID(""))
}

// TestChainReferences covers representative chain references and grammar boundaries.
func TestChainReferences(t *testing.T) {
	t.Parallel()

	t.Run("parses bitcoin and tron chain ids", func(t *testing.T) {
		t.Parallel()

		for _, s := range []string{
			"bip122:000000000933ea01ad0ee984209779ba", // bitcoin testnet4
			"tron:3448148188",                         // tron Nile
		} {
			chainID, err := caip.ParseChainID(s)
			require.NoError(t, err, s)
			require.Equal(t, s, chainID.String(), s)
		}
	})

	t.Run("rejects an empty reference", func(t *testing.T) {
		t.Parallel()

		_, err := caip.ParseChainID("eip155:")
		require.ErrorIs(t, err, caip.ErrInvalidChainReference)
	})

	t.Run("accepts any reference by grammar", func(t *testing.T) {
		t.Parallel()

		// The CAIP-2 reference grammar is [-_a-zA-Z0-9]{1,32}, and
		// "0x2b6653dc" passes it as a string. Whether a namespace's reference
		// must be decimal (as it must for tron) is semantics the chain family
		// enforces, not this package.
		chainID, err := caip.ParseChainID("tron:0x2b6653dc")
		require.NoError(t, err)
		require.Equal(t, "0x2b6653dc", chainID.Reference)
	})
}
