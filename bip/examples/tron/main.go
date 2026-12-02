package main

import (
	"log"

	"github.com/vilna-io/cryptostd/bip"
)

// Tron uses coin type 195 (m/44'/195'/0').
//
//nolint:lll
const xpub = "xpub6CVgemEggsJ74BGza1xtGBPG6yEx2JfnLNhW7UuCAgBC1yUMpSTZnzhuBXkWdsJsJ5eEJNd7B2ndhwh4uJ3VeeDF5USnp6ikv95MBDGVSvk"

func main() {
	pubKey := must(bip.NewAccountPublicKey(xpub))

	// Generate Tron addresses
	for i := range uint32(3) {
		addr := must(pubKey.DeriveExternalAddress(bip.Tron, i))
		log.Printf("Tron address %d: %s\n", i, addr)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
