package bip_test

import (
	"encoding/hex"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bip"
)

// Test keys generated from mnemonic:
// "emotion obscure repair never crowd drink point engine orient target mother pottery cage scrub bid"
//
// Account XPUB (depth=3): m/44'/60'/0'
// External branch XPUB:  m/44'/60'/0'/0
// Internal branch XPUB:  m/44'/60'/0'/1.
const (
	testAccountXpub  = "xpub6C65boiFxJXwpcQoqDkD1qXyKNbic52eiBbNEeKFP7XbWK38SgRcScqoDCynKkB5PQfr2Kr6AAeQ1GEYL4L6xb4vJcG53j232FmJsFFd5Wi"
	testExternalXpub = "xpub6EcxfAYFqE6XB8HPHWtwsPJX98vhtb6BGDgpcfGVTqeJu8ToYAeFPQkM6jcmNopcy6zLr3e6Cw4qeyvx7zT7EetJ2jkZmhsYWgrGUA9hy99"
	testInternalXpub = "xpub6EcxfAYFqE6XEY5Q1Mn6UYE2k7BweMhAMMrqMmNVM1UwdzbbsCpVEqCUu1k6BCyvfEGHVEmfeqs9zhAzT4Zw9EQ6cXMLL83FwFHCbCv6UAi"
	testPrivateXprv  = "xprv9y6jCJBN7vyec8LLjCDCehbEmLmECcJoLxfmSFudpmzcdWhyu97MtpXKMw7qMVtuszTFFxQHh2fHJSSp8Ap4BWGwY9GuUVpD7pCsLVDEFsX"
)

// Simple generator for test purposes — returns hex(public_key).
func mockGenerator(pub *btcec.PublicKey) (string, error) {
	return hex.EncodeToString(pub.SerializeCompressed()), nil
}

func TestParsePublicKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		xpub      string
		wantType  string // "account" or "extended"
		wantDepth uint8
		wantErr   bool
		wantError error
	}{
		{
			name:      "Valid account public key (depth=3)",
			xpub:      testAccountXpub,
			wantType:  "account",
			wantDepth: 3,
		},
		{
			name:      "Valid extended public key (depth=4)",
			xpub:      testExternalXpub,
			wantType:  "extended",
			wantDepth: 4,
		},
		{
			name:      "Private key instead of public",
			xpub:      testPrivateXprv,
			wantErr:   true,
			wantError: bip.ErrExpectedPublicKey,
		},
		{
			name:      "Invalid xpub format",
			xpub:      "invalid-xpub",
			wantErr:   true,
			wantError: bip.ErrInvalidExtendedKey,
		},
		{
			name:      "Empty key",
			xpub:      "",
			wantErr:   true,
			wantError: bip.ErrInvalidExtendedKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pk, err := bip.ParsePublicKey(tt.xpub)

			if tt.wantErr {
				require.Error(t, err)
				require.ErrorIs(t, err, tt.wantError)

				return
			}

			require.NoError(t, err)
			require.NotNil(t, pk)
			require.Equal(t, tt.wantDepth, pk.Depth())
			require.NotEmpty(t, pk.String())

			// Check type using type assertion
			switch tt.wantType {
			case "account":
				_, ok := pk.(*bip.AccountPublicKey)
				require.True(t, ok, "expected AccountPublicKey type")
			case "extended":
				_, ok := pk.(*bip.ExtendedPublicKey)
				require.True(t, ok, "expected ExtendedPublicKey type")
			default:
				t.Fail()
			}
		})
	}
}

func TestNewAccountPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("Valid account key", func(t *testing.T) {
		t.Parallel()

		pk, err := bip.NewAccountPublicKey(testAccountXpub)
		require.NoError(t, err)
		require.NotNil(t, pk)
		require.Equal(t, uint8(3), pk.Depth())
	})

	t.Run("Extended key rejected", func(t *testing.T) {
		t.Parallel()

		_, err := bip.NewAccountPublicKey(testExternalXpub)
		require.Error(t, err)
		require.ErrorIs(t, err, bip.ErrExpectedAccountKey)
	})

	t.Run("Private key rejected", func(t *testing.T) {
		t.Parallel()

		_, err := bip.NewAccountPublicKey(testPrivateXprv)
		require.Error(t, err)
		require.ErrorIs(t, err, bip.ErrExpectedPublicKey)
	})
}

func TestNewExtendedPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("Valid extended key", func(t *testing.T) {
		t.Parallel()

		pk, err := bip.NewExtendedPublicKey(testExternalXpub)
		require.NoError(t, err)
		require.NotNil(t, pk)
		require.Equal(t, uint8(4), pk.Depth())
	})

	t.Run("Account key rejected", func(t *testing.T) {
		t.Parallel()

		_, err := bip.NewExtendedPublicKey(testAccountXpub)
		require.Error(t, err)
		require.ErrorIs(t, err, bip.ErrExpectedExtendedKey)
	})
}

func TestAccountPublicKey_DeriveChange(t *testing.T) {
	t.Parallel()

	pk, err := bip.NewAccountPublicKey(testAccountXpub)
	require.NoError(t, err)

	t.Run("Derive external branch", func(t *testing.T) {
		t.Parallel()

		external, err := pk.DeriveExternal()
		require.NoError(t, err)
		require.NotNil(t, external)
		require.Equal(t, uint8(4), external.Depth())
		require.Equal(t, testExternalXpub, external.String())
	})

	t.Run("Derive internal branch", func(t *testing.T) {
		t.Parallel()

		internal, err := pk.DeriveInternal()
		require.NoError(t, err)
		require.NotNil(t, internal)
		require.Equal(t, uint8(4), internal.Depth())
		require.Equal(t, testInternalXpub, internal.String())
	})

	t.Run("Derive custom change index", func(t *testing.T) {
		t.Parallel()

		change2, err := pk.DeriveChange(2)
		require.NoError(t, err)
		require.NotNil(t, change2)
		require.Equal(t, uint8(4), change2.Depth())
	})
}

func TestAccountPublicKey_DeriveAddresses(t *testing.T) {
	t.Parallel()

	pk, err := bip.NewAccountPublicKey(testAccountXpub)
	require.NoError(t, err)

	t.Run("Derive external address", func(t *testing.T) {
		t.Parallel()

		addr, err := pk.DeriveExternalAddress(mockGenerator, 0)
		require.NoError(t, err)

		// Verify against expected value
		ext, err := hdkeychain.NewKeyFromString(testExternalXpub)
		require.NoError(t, err)
		child0, err := ext.Derive(0)
		require.NoError(t, err)
		pub0, err := child0.ECPubKey()
		require.NoError(t, err)

		expected, _ := mockGenerator(pub0)

		require.Equal(t, expected, addr)
	})

	t.Run("Derive internal address", func(t *testing.T) {
		t.Parallel()

		addr, err := pk.DeriveInternalAddress(mockGenerator, 1)
		require.NoError(t, err)

		// Verify against expected value
		intKey, err := hdkeychain.NewKeyFromString(testInternalXpub)
		require.NoError(t, err)
		child1, err := intKey.Derive(1)
		require.NoError(t, err)
		pub1, err := child1.ECPubKey()
		require.NoError(t, err)

		expected, _ := mockGenerator(pub1)

		require.Equal(t, expected, addr)
	})
}

func TestExtendedPublicKey_DeriveAddress(t *testing.T) {
	t.Parallel()

	pk, err := bip.NewExtendedPublicKey(testExternalXpub)
	require.NoError(t, err)

	t.Run("Derive address at index 0", func(t *testing.T) {
		t.Parallel()

		addr, err := pk.DeriveAddress(mockGenerator, 0)
		require.NoError(t, err)

		// Verify against expected value
		ext, err := hdkeychain.NewKeyFromString(testExternalXpub)
		require.NoError(t, err)
		child0, err := ext.Derive(0)
		require.NoError(t, err)
		pub0, err := child0.ECPubKey()
		require.NoError(t, err)
		expected, _ := mockGenerator(pub0)

		require.Equal(t, expected, addr)
	})

	t.Run("Derive address at index 5", func(t *testing.T) {
		t.Parallel()

		addr, err := pk.DeriveAddress(mockGenerator, 5)
		require.NoError(t, err)

		// Verify against expected value
		ext, err := hdkeychain.NewKeyFromString(testExternalXpub)
		require.NoError(t, err)
		child5, err := ext.Derive(5)
		require.NoError(t, err)
		pub5, err := child5.ECPubKey()
		require.NoError(t, err)
		expected, _ := mockGenerator(pub5)

		require.Equal(t, expected, addr)
	})
}
