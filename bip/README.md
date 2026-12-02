# BIP Package

Hierarchical deterministic (HD) wallet address derivation from extended public keys following BIP32/44/49/84/86.

Import: `github.com/vilna-io/cryptostd/bip`.

## Overview

This package provides a secure, high-performance implementation for deriving cryptocurrency addresses from extended public keys (xpub). It supports multiple cryptocurrencies and address formats while maintaining strict BIP standard compliance.

## Key Components

### Path (`path.go`)
BIP32 derivation path parser and validator with support for standard HD wallet paths.

- **Path Structure**: `m/purpose'/coinType'/account'/change/index`
- **Depth Levels**: 3 (account), 4 (change), 5 (address)
- **Validation**: Enforces hardened derivation rules for purpose, coin type, and account
- **Builder Pattern**: Construct paths programmatically with type safety

### PublicKey (`public_key.go`)
Extended public key management and address derivation engine with two distinct key types.

- **AccountPublicKey** (depth=3): Account-level keys that can derive change branches and addresses
- **ExtendedPublicKey** (depth=4): Change-level keys that derive addresses directly
- **ParsePublicKey**: Automatically returns the correct key type based on depth
- **Network Detection**: Automatic recognition of mainnet/testnet/signet/regtest
- **Thread-Safe**: Concurrent address generation support

### Address Generators

#### Bitcoin (`bitcoin.go`)
- **Legacy P2PKH** (BIP44): Addresses starting with "1" (mainnet)
- **Nested SegWit P2SH** (BIP49): Addresses starting with "3" (mainnet)
- **Native SegWit P2WPKH** (BIP84): Addresses starting with "bc1" (mainnet)
- **Network Support**: Mainnet, Testnet3, Signet, Regtest

#### Ethereum (`ethereum.go`)
- **EVM Compatible**: Standard 20-byte Ethereum addresses
- **Format**: Hexadecimal with "0x" prefix
- **Derivation**: Keccak256 hash of uncompressed public key

#### Tron (`tron.go`)
- **Format**: Base58Check encoded addresses
- **Network Prefix**: 0x41 for mainnet
- **Length**: 34 characters

## Usage Examples

### Basic Address Generation

```go
// Working with account-level keys (depth=3)
accountKey, err := bip.NewAccountPublicKey(accountXpub)
if err != nil {
    return err
}

// Generate external addresses
btcAddr, err := accountKey.DeriveExternalAddress(bip.BitcoinMainnet.NativeSegWitP2WPKH, 0)
ethAddr, err := accountKey.DeriveExternalAddress(bip.Ethereum, 0)
tronAddr, err := accountKey.DeriveExternalAddress(bip.Tron, 0)

// Generate internal (change) addresses
changeAddr, err := accountKey.DeriveInternalAddress(bip.BitcoinMainnet.LegacyP2PKH, 0)

// Working with extended/change-level keys (depth=4)
extKey, err := bip.NewExtendedPublicKey(extendedXpub)
if err != nil {
    return err
}

// Generate addresses directly (change already set)
addr, err := extKey.DeriveAddress(bip.Ethereum, 0)

// Auto-detect key type using ParsePublicKey
publicKey, err := bip.ParsePublicKey(xpub)
if err != nil {
    return err
}

switch pk := publicKey.(type) {
case *bip.AccountPublicKey:
    // Handle account-level key
    addr, err = pk.DeriveExternalAddress(bip.Ethereum, 0)
case *bip.ExtendedPublicKey:
    // Handle extended key
    addr, err = pk.DeriveAddress(bip.Ethereum, 0)
}
```

### Path Manipulation

```go
// Parse existing path
path, err := bip.ParsePath("m/44'/0'/0'/0/0")

// Build path programmatically
path := bip.NewPath(44, 0, 0).
    SetChange(0).
    SetIndex(0)

// Check path type
if path.IsAccount() {
    // Account-level path (depth=3)
}
```

### Advanced Usage

For complete examples, see the `examples/` directory:
- `examples/bitcoin/` - Bitcoin address generation with all formats
- `examples/ethereum/` - Ethereum address derivation
- `examples/tron/` - Tron address generation
- `examples/path/` - Path parsing and manipulation
- `examples/key_types/` - Working with different key depths
- `examples/batch/` - Batch address generation

## Performance

Benchmark results on Apple M1 (macOS, ARM64):

| Operation | Time | Memory | Allocations |
|-----------|------|--------|-------------|
| Path parsing | ~91ns | 68 B | 1 alloc |
| New AccountPublicKey | ~14.6μs | 752 B | 11 allocs |
| New ExtendedPublicKey | ~14.6μs | 752 B | 11 allocs |
| Ethereum address | ~118μs | 3,505 B | 39 allocs |
| Bitcoin Legacy P2PKH | ~117μs | 3,552 B | 38 allocs |
| Bitcoin Nested SegWit | ~117μs | 4,440 B | 46 allocs |
| Bitcoin Native SegWit | ~120μs | 3,648 B | 40 allocs |
| Tron address | ~118μs | 3,392 B | 37 allocs |
| Extended key derivation | ~67μs | 2,025 B | 25 allocs |

### Batch Performance

| Operation | Time | Memory | Allocations |
|-----------|------|--------|-------------|
| 10 Ethereum addresses | ~1.2ms | 35 KB | 391 allocs |
| 100 Ethereum addresses | ~11.7ms | 352 KB | 3,901 allocs |
| 1000 Ethereum addresses | ~117ms | 3.5 MB | 39,005 allocs |

Run benchmarks: `go test -bench=. -benchmem -benchtime=10s`

## Security Features

- **Input Validation**: Comprehensive validation of all inputs
- **Thread Safety**: Safe concurrent address generation
- **Memory Safety**: No memory leaks, proper cleanup
- **Boundary Checks**: Safe handling of uint32 limits
- **Error Handling**: Detailed error messages for debugging

## Testing

```bash
# Run all tests
go test -v ./...

# Run with race detector
go test -race ./...

# Run benchmarks
go test -bench=. -benchmem

# Check coverage
go test -cover ./...
```

## Standards Compliance

- **BIP32**: Hierarchical Deterministic Wallets
- **BIP44**: Multi-Account Hierarchy for Deterministic Wallets
- **BIP49**: Derivation scheme for P2WPKH-nested-in-P2SH
- **BIP84**: Derivation scheme for P2WPKH

## Dependencies

- `github.com/btcsuite/btcd/address/v2`, `btcutil/v2/hdkeychain`, `chaincfg/v2`, `txscript/v2`, `btcec/v2`
- `golang.org/x/crypto` - Keccak-256 for Ethereum and Tron addresses
## Split btcd migration

The public facade and cryptostd-owned error sentinels are preserved. Address primitives now use `address/v2`; BIP32 keys use `btcutil/v2/hdkeychain`. Errors from these dependencies retain wrapping but have new package identities. Callers using `errors.Is` or `errors.As` with legacy btcutil/hdkeychain/bech32 errors must migrate to the corresponding v2 imports. `btcec/v2` remains unchanged. This migration does not connect the independent cryptostd modules.
