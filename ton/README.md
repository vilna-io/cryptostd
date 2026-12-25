# ton

TON address: parsing of the user-friendly and raw forms on mainnet and
testnet, the canonical spelling, and the address of a standard wallet
contract from an Ed25519 public key.

Import: `github.com/vilna-io/cryptostd/ton`.

## API

- `type Network uint8` with `Mainnet` and `Testnet`
- `type Address struct` (network, workchain, 32-byte account id); comparable
  with `==`; the zero value is the mainnet account `0:00…00`, so it cannot mean
  "no address"
- `Parse(s string) (Address, error)` accepts a user-friendly spelling in either
  base64 alphabet, bounceable or not; the network comes from its testnet flag
- `ParseRaw(net Network, s string) (Address, error)` accepts
  `<workchain>:<64 hex characters>` for the network the caller names
- `FromBytes(net Network, workchain int8, account []byte) (Address, error)`
  requires workchain 0 or -1 and exactly 32 bytes
- `FromPublicKey(net Network, version WalletVersion, subwallet uint32, hexPubKey string) (Address, error)`
  returns the address of a wallet v4r2 or v5r1 contract in workchain 0
- `UnsafeParse`, `UnsafeFromBytes` skip validation and panic on short input
- `(Address) String() string` returns the canonical spelling; `Raw()` returns
  the raw form; `Network()`, `Workchain()` read the parts; `Bytes()` returns a
  copy of the account id
- `type WalletVersion uint8` with `WalletV4R2` and `WalletV5R1`; `MaxSubwallet`
- `ErrInvalidAddress`, `ErrInvalidPublicKey`, `ErrInvalidWallet`

Only standard addresses in workchains 0 and -1 are supported.

## Forms

The user-friendly form is 36 bytes in base64 without padding (48 characters):
a tag, the workchain byte, the 32-byte account id and a CRC16 checksum. The tag
says whether the address is bounceable and whether it is meant for testnet,
which gives four prefixes per workchain:

| | Workchain 0 | Workchain -1 |
| --- | --- | --- |
| Mainnet, bounceable | `EQ` | `Ef` |
| Mainnet, non-bounceable | `UQ` | `Uf` |
| Testnet, bounceable | `kQ` | `kf` |
| Testnet, non-bounceable | `0Q` | `0f` |

The same bytes may be written in the URL-safe alphabet (`-`, `_`) or the
standard one (`+`, `/`). `Parse` accepts either, but refuses a string that
mixes them. The bounceable flag is a hint to the sender and is not kept: both
spellings of an account parse to equal addresses.

The raw form, `0:<hex>` or `-1:<hex>`, has neither a checksum nor a network.
`Parse` refuses it; `ParseRaw` accepts it for the network the caller passes.

`String()` returns one canonical spelling for each address: URL-safe,
non-bounceable, with the testnet flag on testnet (`UQ…` on mainnet, `0Q…` on
testnet in workchain 0).

## Wallet addresses

On TON a wallet is a contract, and its address is the hash of the contract's
code and initial data. `FromPublicKey` computes it for the standard wallet
contracts v4r2 and v5r1 without network access. The address depends on:

- the wallet version: v4r2 and v5r1 have different code, so the same key gives
  different addresses;
- the subwallet number, from 0 to `MaxSubwallet` (32767). Wallet applications
  show subwallet 0. Other numbers give further addresses controlled by the same
  key, so one public key yields many addresses without the private key;
- for v5r1, the network: its wallet id includes the network id, so one key has
  different v5r1 accounts on mainnet and testnet. A v4r2 account is the same on
  both networks; only the spelling differs.

TON keys are Ed25519. A BIP32 extended public key (xpub) cannot be used to
derive them: Ed25519 key derivation as TON wallets use it (SLIP-0010) is
hardened only and needs the private key. Subwallet numbers are the way to get
many addresses from one public key.

Each address is a separate contract. It is deployed by its first outgoing
transaction, and moving funds out of it needs TON on that address for fees.

The public key is checked for length only: the contract stores any 256 bits.

## Dependencies

None.

## Example

```go
addr, err := ton.Parse("EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs")
if err != nil {
    return err
}
fmt.Println(addr.Raw())    // 0:b113a994b5024a16719f69139328eb759596c38a25f59028b146fecdc3621dfe
fmt.Println(addr.String()) // UQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_p0p
```

```go
key := "79b5562e8fe654f94078b112e8a98ba7901f853ae695bed7e0e3910bad049664"
for subwallet := range uint32(2) {
    wallet, err := ton.FromPublicKey(ton.Mainnet, ton.WalletV5R1, subwallet, key)
    if err != nil {
        return err
    }
    fmt.Println(subwallet, wallet)
}
// 0 UQAr-0CWw3flKJwG-ko4i67ZVCHJdgDqEaYKYIoUIVSFtYhX
// 1 UQA9xDtVTp-SonNm8qxg5rMomXnaODlpM3HSpVfO7lxZLHgb
```
