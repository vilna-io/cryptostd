package bip_test

import (
	"strconv"
	"testing"

	"github.com/vilna-io/cryptostd/bip"
)

// Test xpub keys for benchmarking.
const (
	benchAccountXpub  = "xpub6C65boiFxJXwpcQoqDkD1qXyKNbic52eiBbNEeKFP7XbWK38SgRcScqoDCynKkB5PQfr2Kr6AAeQ1GEYL4L6xb4vJcG53j232FmJsFFd5Wi"
	benchExtendedXpub = "xpub6EcxfAYFqE6XB8HPHWtwsPJX98vhtb6BGDgpcfGVTqeJu8ToYAeFPQkM6jcmNopcy6zLr3e6Cw4qeyvx7zT7EetJ2jkZmhsYWgrGUA9hy99"
)

// ============================================================================
// Path Operations Benchmarks
// ============================================================================

func BenchmarkParsePath(b *testing.B) {
	paths := []string{
		"m/44'/0'/0'",
		"m/49'/0'/0'/0",
		"m/84'/0'/0'/0/0",
		"m/44'/60'/0'/0/100",
	}

	for i := 0; b.Loop(); i++ {
		_, _ = bip.ParsePath(paths[i%len(paths)])
	}
}

func BenchmarkPath_String(b *testing.B) {
	path := bip.NewPath(44, 0, 0).SetChange(0).SetIndex(0)

	for b.Loop() {
		_ = path.String()
	}
}

// ============================================================================
// PublicKey Operations Benchmarks
// ============================================================================

func BenchmarkNewAccountPublicKey(b *testing.B) {
	for b.Loop() {
		_, _ = bip.NewAccountPublicKey(benchAccountXpub)
	}
}

func BenchmarkNewExtendedPublicKey(b *testing.B) {
	for b.Loop() {
		_, _ = bip.NewExtendedPublicKey(benchExtendedXpub)
	}
}

// ============================================================================
// Bitcoin Address Generation Benchmarks
// ============================================================================

func BenchmarkBitcoin_LegacyP2PKH(b *testing.B) {
	pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)

	for i := uint32(0); b.Loop(); i++ {
		_, _ = pk.DeriveAddress(bip.BitcoinMainnet.LegacyP2PKH, i)
	}
}

func BenchmarkBitcoin_NestedSegWitP2SH(b *testing.B) {
	pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)

	for i := uint32(0); b.Loop(); i++ {
		_, _ = pk.DeriveAddress(bip.BitcoinMainnet.NestedSegWitP2SH, i)
	}
}

func BenchmarkBitcoin_NativeSegWitP2WPKH(b *testing.B) {
	pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)

	for i := uint32(0); b.Loop(); i++ {
		_, _ = pk.DeriveAddress(bip.BitcoinMainnet.NativeSegWitP2WPKH, i)
	}
}

// ============================================================================
// Ethereum Address Generation Benchmarks
// ============================================================================

func BenchmarkEthereum(b *testing.B) {
	pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)

	for i := uint32(0); b.Loop(); i++ {
		_, _ = pk.DeriveAddress(bip.Ethereum, i)
	}
}

// ============================================================================
// Tron Address Generation Benchmarks
// ============================================================================

func BenchmarkTron(b *testing.B) {
	pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)

	for i := uint32(0); b.Loop(); i++ {
		_, _ = pk.DeriveAddress(bip.Tron, i)
	}
}

// ============================================================================
// Batch Address Generation Benchmarks
// ============================================================================

func BenchmarkBatchAddressGeneration(b *testing.B) {
	benchmarks := []struct {
		name      string
		generator func(pk *bip.ExtendedPublicKey, i uint32) (string, error)
	}{
		{"ethereum", func(pk *bip.ExtendedPublicKey, i uint32) (string, error) {
			return pk.DeriveAddress(bip.Ethereum, i)
		}},
		{"tron", func(pk *bip.ExtendedPublicKey, i uint32) (string, error) {
			return pk.DeriveAddress(bip.Tron, i)
		}},
		{"bitcoin-LegacyP2PKH", func(pk *bip.ExtendedPublicKey, i uint32) (string, error) {
			return pk.DeriveAddress(bip.BitcoinMainnet.LegacyP2PKH, i)
		}},
		{"bitcoin-NestedSegWitP2SH", func(pk *bip.ExtendedPublicKey, i uint32) (string, error) {
			return pk.DeriveAddress(bip.BitcoinMainnet.NestedSegWitP2SH, i)
		}},
		{"bitcoin-NativeSegWitP2WPKH", func(pk *bip.ExtendedPublicKey, i uint32) (string, error) {
			return pk.DeriveAddress(bip.BitcoinMainnet.NativeSegWitP2WPKH, i)
		}},
	}

	for _, bm := range benchmarks {
		for _, count := range []int{100, 1_000, 10_000} {
			b.Run(strconv.Itoa(count)+"-"+bm.name, func(b *testing.B) {
				pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)

				b.ResetTimer()
				for b.Loop() {
					addresses := make([]string, count)
					for j := range count {
						addresses[j], _ = bm.generator(pk, uint32(j))
					}
					_ = addresses
				}
			})
		}
	}
}

// ============================================================================
// Memory Allocation Benchmarks
// ============================================================================

func BenchmarkMemoryAllocations(b *testing.B) {
	b.Run("ParsePath", func(b *testing.B) {
		b.ReportAllocs()
		path := "m/44'/0'/0'/0/0"

		for b.Loop() {
			_, _ = bip.ParsePath(path)
		}
	})

	b.Run("NewAccountPublicKey", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_, _ = bip.NewAccountPublicKey(benchAccountXpub)
		}
	})

	b.Run("NewExtendedPublicKey", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_, _ = bip.NewExtendedPublicKey(benchExtendedXpub)
		}
	})

	b.Run("GenerateEthereumAddress", func(b *testing.B) {
		pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)
		b.ReportAllocs()

		for b.Loop() {
			_, _ = pk.DeriveAddress(bip.Ethereum, 0)
		}
	})

	b.Run("GenerateBitcoinAddress", func(b *testing.B) {
		pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)
		b.ReportAllocs()

		for b.Loop() {
			_, _ = pk.DeriveAddress(bip.BitcoinMainnet.NativeSegWitP2WPKH, 0)
		}
	})

	b.Run("GenerateTronAddress", func(b *testing.B) {
		pk, _ := bip.NewExtendedPublicKey(benchExtendedXpub)
		b.ReportAllocs()

		for b.Loop() {
			_, _ = pk.DeriveAddress(bip.Tron, 0)
		}
	})
}
