package main

import (
	"log"

	"github.com/vilna-io/cryptostd/bip"
)

// Bitcoin xpub (BIP44/49/84 compatible).
//
//nolint:lll
const (
	// xpub for BIB 44.
	xpub = "xpub6DN29KrdYsaXxm6vdFTefeY8oKuoc7h8yLWJ65HMToJ87xJ4pspZMkasHJ2uh2uaRUwmtxL7ZD1k3MukF4eCR6U9GRmKFPsWAYUkAgA34jG"
	// ypub for BIB 49.
	ypub = "ypub6XFmQvXDMTnk1TjDeShzTERk9upQJBNJT75GaWsogMPVNfVG7fu6uy9kxu6Nx7g7p6FwX79mKAFqENsSwzJvgUqiyU2wqfir7i9CjYm5iJ3"
	// zpub for BIP 84.
	zpub = "zpub6rJzZzhkNcpB7axQzudwKeky8xE5LSZKknVP41Yv5BFe5LJZGC2Axi6R4aEXEUisNG47UDma1oL7MUu9fwcHoKknuscQiYUur6tEx13BLS6"
)

func main() {
	pubKey44 := must(bip.NewAccountPublicKey(xpub))
	pubKey49 := must(bip.NewAccountPublicKey(ypub))
	pubKey84 := must(bip.NewAccountPublicKey(zpub))

	// Legacy address (BIP44)
	addr := must(pubKey44.DeriveExternalAddress(bip.BitcoinMainnet.LegacyP2PKH, 0))
	log.Println("Legacy (external):\t\t", addr)
	addr = must(pubKey44.DeriveInternalAddress(bip.BitcoinMainnet.LegacyP2PKH, 0))
	log.Println("Legacy (internal):\t\t", addr)

	log.Println("---")

	// Nested SegWit (BIP49)
	addr = must(pubKey49.DeriveExternalAddress(bip.BitcoinMainnet.NestedSegWitP2SH, 0))
	log.Println("Nested SegWit (external):\t", addr)
	addr = must(pubKey49.DeriveInternalAddress(bip.BitcoinMainnet.NestedSegWitP2SH, 0))
	log.Println("Nested SegWit (internal):\t", addr)

	log.Println("---")

	// Native SegWit (BIP84)
	addr = must(pubKey84.DeriveExternalAddress(bip.BitcoinMainnet.NativeSegWitP2WPKH, 0))
	log.Println("Native SegWit (external):\t", addr)
	addr = must(pubKey84.DeriveInternalAddress(bip.BitcoinMainnet.NativeSegWitP2WPKH, 0))
	log.Println("Native SegWit (internal):\t", addr)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
