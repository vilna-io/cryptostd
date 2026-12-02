package main

import (
	"log"

	"github.com/vilna-io/cryptostd/bip"
)

//
//nolint:lll
const xpub = "xpub6C65boiFxJXwpcQoqDkD1qXyKNbic52eiBbNEeKFP7XbWK38SgRcScqoDCynKkB5PQfr2Kr6AAeQ1GEYL4L6xb4vJcG53j232FmJsFFd5Wi"

func main() {
	pubKey := must(bip.NewAccountPublicKey(xpub))

	// Batch generate 100 addresses
	addresses := make([]string, 100)
	for i := range uint32(100) {
		addresses[i] = must(pubKey.DeriveExternalAddress(bip.Ethereum, i))
	}

	// Show first and last
	log.Println("First:", addresses[0])
	log.Println("Last:", addresses[99])
	log.Printf("Total: %d addresses\n", len(addresses))
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
