package bip

import (
	"github.com/btcsuite/btcd/address/v2"
	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/btcsuite/btcd/chaincfg/v2"
	"github.com/btcsuite/btcd/txscript/v2"
)

type BitcoinNetwork struct {
	params *chaincfg.Params
}

//nolint:gochecknoglobals
var (
	BitcoinMainnet = BitcoinNetwork{params: &chaincfg.MainNetParams}
	BitcoinTestnet = BitcoinNetwork{params: &chaincfg.TestNet3Params}
)

// LegacyP2PKH generates a BIP44 legacy P2PKH address from a derived public key.
// Derivation path structure:
//
//	m / 44' / coin_type' / account' / change / index
//
// Address characteristics:
//   - Format: P2PKH
//   - Prefix: "1" on mainnet, "m"/"n" on testnet (depending on network params).
func (b *BitcoinNetwork) LegacyP2PKH(pub *btcec.PublicKey) (string, error) {
	hash := address.Hash160(pub.SerializeCompressed())
	addr, err := address.NewAddressPubKeyHash(hash, b.params)
	if err != nil {
		return "", err //nolint:wrapcheck // btcutil error returned as is; wrapping changes its text and is a separate change
	}

	return addr.EncodeAddress(), nil
}

// NestedSegWitP2SH generates a BIP49 nested SegWit P2SH-P2WPKH address from a derived public key.
// Derivation path structure:
//
//	m / 49' / coin_type' / account' / change / index
//
// Address characteristics:
//   - Format: P2SH-wrapped SegWit (P2SH-P2WPKH)
//   - Prefix: "3" on mainnet, "2" on testnet (depending on network params).
func (b *BitcoinNetwork) NestedSegWitP2SH(pub *btcec.PublicKey) (string, error) {
	hash := address.Hash160(pub.SerializeCompressed())
	witnessProgram, err := txscript.NewScriptBuilder().
		AddOp(txscript.OP_0).AddData(hash).Script()
	if err != nil {
		return "", err //nolint:wrapcheck // btcutil error returned as is; wrapping changes its text and is a separate change
	}

	addr, err := address.NewAddressScriptHash(witnessProgram, b.params)
	if err != nil {
		return "", err //nolint:wrapcheck // btcutil error returned as is; wrapping changes its text and is a separate change
	}

	return addr.EncodeAddress(), nil
}

// NativeSegWitP2WPKH generates a BIP84 native SegWit (bech32) P2WPKH address from a derived public key.
// Derivation path structure:
//
//	m / 84' / coin_type' / account' / change / index
//
// Address characteristics:
//   - Format: native SegWit (P2WPKH)
//   - Prefix: "bc1q" on mainnet, "tb1q" on testnet (depending on network params).
func (b *BitcoinNetwork) NativeSegWitP2WPKH(pub *btcec.PublicKey) (string, error) {
	hash := address.Hash160(pub.SerializeCompressed())
	addr, err := address.NewAddressWitnessPubKeyHash(hash, b.params)
	if err != nil {
		return "", err //nolint:wrapcheck // btcutil error returned as is; wrapping changes its text and is a separate change
	}

	return addr.EncodeAddress(), nil
}

// TaprootP2TR generates a BIP86 Taproot P2TR address from a derived public key.
// Derivation path structure:
//
//	m / 86' / coin_type' / account' / change / index
//
// Address characteristics:
//   - Format: Pay-to-Taproot (P2TR)
//   - Prefix: "bc1p" on mainnet, "tb1p" on testnet
//   - Uses x-only (32-byte) Taproot-tweaked public key (BIP-341 key-path spend, no script tree)
func (b *BitcoinNetwork) TaprootP2TR(pub *btcec.PublicKey) (string, error) {
	// BIP-86: tweak the internal key with no script tree (key-path only).
	tweakedKey := txscript.ComputeTaprootKeyNoScript(pub)

	addr, err := address.NewAddressTaproot(schnorr.SerializePubKey(tweakedKey), b.params)
	if err != nil {
		return "", err //nolint:wrapcheck // btcutil error returned as is; wrapping changes its text and is a separate change
	}

	return addr.EncodeAddress(), nil
}
