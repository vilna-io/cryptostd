package main

import (
	"log"

	"github.com/vilna-io/cryptostd/bip"
)

func main() {
	// Parse path from string
	path := must(bip.ParsePath("m/44'/0'/0'/0/0"))

	log.Printf("Purpose: %d\n", path.Purpose())
	log.Printf("CoinType: %d\n", path.CoinType())
	log.Printf("Account: %d\n", path.Account())
	log.Printf("Depth: %d\n", path.Depth())

	// Build path programmatically
	path2 := bip.NewPath(44, 60, 0) // m/44'/60'/0'
	path2 = path2.SetChange(0)      // m/44'/60'/0'/0
	path2 = path2.SetIndex(5)       // m/44'/60'/0'/0/5
	log.Println("Built path:", path2.String())

	// Check path type
	log.Println("Is account level:", path2.IsAccount())
	log.Println("Is address level:", path2.IsAddress())

	// Compare paths
	path3 := must(bip.ParsePath("m/44'/60'/0'/0/5"))
	log.Println("Paths equal:", path2 == path3)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
