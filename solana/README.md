# solana

Solana address: a 32-byte Ed25519 public key in Base58, with parsing,
hex and byte forms, and construction from a Base58 public key.

Import: `github.com/vilna-io/cryptostd/solana`.

## API

- `type Address [32]byte`
- `Parse(s string) (Address, error)` accepts Base58 that decodes to 32 bytes
- `FromHex(str string) (Address, error)` accepts 64 hex characters, with or
  without `0x`
- `FromBytes(b []byte) (Address, error)` requires exactly 32 bytes
- `FromPublicKey(base58PubKey string) (Address, error)` is `Parse` for a
  public key: on Solana the address is the key
- `UnsafeParse`, `UnsafeFromHex`, `UnsafeFromBytes` skip validation
- `(Address) String() string` and `ToBase58()` return Base58; `ToHex()`
  returns hex; `Bytes()` returns a copy
- `ErrInvalidAddress`, `ErrInvalidPublicKey`

## Dependencies

`github.com/btcsuite/btcd/btcutil/base58`.

## Example

```go
addr, err := solana.Parse("So11111111111111111111111111111111111111112")
if err != nil {
    return err
}
fmt.Println(addr.ToHex())
```
