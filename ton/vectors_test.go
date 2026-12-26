package ton_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/ton"
)

// vectors are reference values produced by an independent TON implementation.
type vectors struct {
	Addresses []addressVector `json:"addresses"`
	Wallets   []walletVector  `json:"wallets"`
}

type addressVector struct {
	Raw        string `json:"raw"`
	Network    string `json:"network"`
	Bounceable bool   `json:"bounceable"`
	URL        string `json:"url"`
	Std        string `json:"std"`
}

type walletVector struct {
	PublicKey string `json:"public_key"`
	Version   string `json:"version"`
	Network   string `json:"network"`
	Subwallet uint32 `json:"subwallet"`
	Raw       string `json:"raw"`
	Canonical string `json:"canonical"`
}

func loadVectors(t *testing.T) vectors {
	t.Helper()

	data, err := os.ReadFile("testdata/vectors.json")
	require.NoError(t, err)

	var v vectors
	require.NoError(t, json.Unmarshal(data, &v))

	return v
}

func network(t *testing.T, name string) ton.Network {
	t.Helper()

	switch name {
	case "mainnet":
		return ton.Mainnet
	case "testnet":
		return ton.Testnet
	default:
		t.Fatalf("unknown network %q", name)

		return 0
	}
}
