package main

import (
	"log"

	"github.com/vilna-io/cryptostd/bip"
)

// Ethereum xpub (m/44'/60'/0').
//
//nolint:lll
const xpub = "xpub6C65boiFxJXwpcQoqDkD1qXyKNbic52eiBbNEeKFP7XbWK38SgRcScqoDCynKkB5PQfr2Kr6AAeQ1GEYL4L6xb4vJcG53j232FmJsFFd5Wi"

func main() {
	pubKey := must(bip.NewAccountPublicKey(xpub))

	// Generate first 5 addresses
	for i := range uint32(5) {
		addr := must(pubKey.DeriveExternalAddress(bip.Ethereum, i))
		log.Printf("Address %d: %s\n", i, addr)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
