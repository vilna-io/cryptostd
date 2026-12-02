package bip_test

import (
	"testing"

	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bip"
)

// These boundary tests catch lost wrapping and accidental hardened derivation.
func TestPublicKey_DependencyErrors(t *testing.T) {
	t.Parallel()

	t.Run("checksum", func(t *testing.T) {
		t.Parallel()

		_, err := bip.ParsePublicKey(testAccountXpub[:len(testAccountXpub)-1] + "j")
		require.ErrorIs(t, err, bip.ErrInvalidExtendedKey)
		require.ErrorIs(t, err, hdkeychain.ErrBadChecksum)
	})

	t.Run("hardened change", func(t *testing.T) {
		t.Parallel()

		key, err := bip.NewAccountPublicKey(testAccountXpub)
		require.NoError(t, err)
		derived, err := key.DeriveChange(hdkeychain.HardenedKeyStart)
		require.Nil(t, derived)
		require.ErrorIs(t, err, bip.ErrDeriveChangeFailed)
		require.ErrorIs(t, err, hdkeychain.ErrDeriveHardFromPublic)
	})

	t.Run("hardened address", func(t *testing.T) {
		t.Parallel()

		key, err := bip.NewExtendedPublicKey(testExternalXpub)
		require.NoError(t, err)
		address, err := key.DeriveAddress(bip.Ethereum, hdkeychain.HardenedKeyStart)
		require.Empty(t, address)
		require.ErrorIs(t, err, bip.ErrDeriveAddressFailed)
		require.ErrorIs(t, err, hdkeychain.ErrDeriveHardFromPublic)
	})
}
