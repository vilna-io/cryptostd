package ton_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/ton"
)

const publicKey = "79b5562e8fe654f94078b112e8a98ba7901f853ae695bed7e0e3910bad049664"

func walletVersion(t *testing.T, name string) ton.WalletVersion {
	t.Helper()

	switch name {
	case "v4r2":
		return ton.WalletV4R2
	case "v5r1":
		return ton.WalletV5R1
	default:
		t.Fatalf("unknown wallet version %q", name)

		return 0
	}
}

func TestFromPublicKey_matchesTheReferenceVectors(t *testing.T) {
	t.Parallel()

	v := loadVectors(t)
	require.NotEmpty(t, v.Wallets)

	for _, row := range v.Wallets {
		net, version := network(t, row.Network), walletVersion(t, row.Version)
		for _, key := range []string{row.PublicKey, "0x" + row.PublicKey} {
			addr, err := ton.FromPublicKey(net, version, row.Subwallet, key)
			require.NoError(t, err, row)
			require.Equal(t, row.Raw, addr.Raw(), row)
			require.Equal(t, row.Canonical, addr.String(), row)
			require.Equal(t, net, addr.Network(), row)
		}
	}
}

func TestFromPublicKey_networkChangesV5R1AndNotV4R2(t *testing.T) {
	t.Parallel()

	derive := func(net ton.Network, version ton.WalletVersion) ton.Address {
		addr, err := ton.FromPublicKey(net, version, 0, publicKey)
		require.NoError(t, err)

		return addr
	}

	require.NotEqual(t, derive(ton.Mainnet, ton.WalletV5R1).Raw(), derive(ton.Testnet, ton.WalletV5R1).Raw())

	mainnet, testnet := derive(ton.Mainnet, ton.WalletV4R2), derive(ton.Testnet, ton.WalletV4R2)
	require.Equal(t, mainnet.Raw(), testnet.Raw())
	require.NotEqual(t, mainnet.String(), testnet.String())
}

func TestFromPublicKey_refuses(t *testing.T) {
	t.Parallel()

	keys := map[string]string{
		"empty":            "",
		"62 hex":           publicKey[:62],
		"66 hex":           publicKey + "00",
		"non-hex":          publicKey[:63] + "g",
		"prefix only":      "0x",
		"upper-case 0X":    "0X" + publicKey,
		"inner whitespace": publicKey[:32] + " " + publicKey[33:],
	}
	for name, key := range keys {
		_, err := ton.FromPublicKey(ton.Mainnet, ton.WalletV5R1, 0, key)
		require.ErrorIs(t, err, ton.ErrInvalidPublicKey, name)
	}

	_, err := ton.FromPublicKey(ton.Mainnet, ton.WalletV5R1, 0, strings.ToUpper(publicKey))
	require.NoError(t, err, "upper-case hex")

	for _, version := range []ton.WalletVersion{0, 3} {
		_, err := ton.FromPublicKey(ton.Mainnet, version, 0, publicKey)
		require.ErrorIs(t, err, ton.ErrInvalidWallet, version)
	}

	_, err = ton.FromPublicKey(ton.Mainnet, ton.WalletV4R2, ton.MaxSubwallet+1, publicKey)
	require.ErrorIs(t, err, ton.ErrInvalidWallet)
	_, err = ton.FromPublicKey(ton.Mainnet, ton.WalletV5R1, ton.MaxSubwallet, publicKey)
	require.NoError(t, err)

	_, err = ton.FromPublicKey(ton.Network(2), ton.WalletV5R1, 0, publicKey)
	require.ErrorIs(t, err, ton.ErrInvalidAddress, "unknown network")
}
