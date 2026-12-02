//go:build ignore

package main

import (
	"log"

	"github.com/vilna-io/cryptostd/bip"
)

// Account-level key (depth=3, m/44'/0'/0')
const accountXpub = "xpub6C65boiFxJXwpcQoqDkD1qXyKNbic52eiBbNEeKFP7XbWK38SgRcScqoDCynKkB5PQfr2Kr6AAeQ1GEYL4L6xb4vJcG53j232FmJsFFd5Wi" //nolint:lll

// Extended key (depth=4, m/44'/0'/0'/0)
const extendedXpub = "xpub6EcxfAYFqE6XB8HPHWtwsPJX98vhtb6BGDgpcfGVTqeJu8ToYAeFPQkM6jcmNopcy6zLr3e6Cw4qeyvx7zT7EetJ2jkZmhsYWgrGUA9hy99" //nolint:lll

func main() {
	// Account key requires both change and index
	accountPk := must(bip.NewAccountPublicKey(accountXpub))
	log.Println("Account key type:", accountPk.Kind())
	addr := must(accountPk.DeriveExternalAddress(bip.Ethereum, 0))
	log.Println("Account derived:", addr)

	// Extended key only needs index (change already set)
	extendedPk := must(bip.NewExtendedPublicKey(extendedXpub))
	log.Println("Extended key type:", extendedPk.Kind())
	addr = must(extendedPk.DeriveAddress(bip.Ethereum, 0))
	log.Println("Extended derived:", addr)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
