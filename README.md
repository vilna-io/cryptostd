# cryptostd

[Apache-2.0 license](LICENSE) · [Security reporting](SECURITY.md)

Blockchain primitives: CAIP identifiers, per-family
address types, HD derivation from extended public keys.

Each module is its own Go module with a separate `go.mod` and version tag.

## Modules

| Module | Description | Import |
|--------|-------------|--------|
| [caip](caip/) | CAIP-2 chain ID, CAIP-10 account ID, CAIP-19 asset type and asset ID: parsing, validation, string form. No dependencies. | `github.com/vilna-io/cryptostd/caip` |
| [evm](evm/) | EVM address: EIP-55 checksum parsing and output, bytes, public-key derivation. | `github.com/vilna-io/cryptostd/evm` |
| [tron](tron/) | Tron address: Base58Check, 21-byte and hex forms, public-key derivation. | `github.com/vilna-io/cryptostd/tron` |
| [bitcoin](bitcoin/) | Bitcoin address: P2PKH, P2SH, P2WPKH, P2TR on mainnet and testnet; payload, scriptPubKey, public-key derivation. | `github.com/vilna-io/cryptostd/bitcoin` |
| [solana](solana/) | Solana address: 32-byte key in Base58, hex and byte forms. | `github.com/vilna-io/cryptostd/solana` |
| [ton](ton/) | TON address: user-friendly and raw forms on mainnet and testnet, wallet contract address from an Ed25519 public key. No dependencies. | `github.com/vilna-io/cryptostd/ton` |
| [bip](bip/) | BIP32/44/49/84/86 derivation paths and address derivation from xpub for Bitcoin, Ethereum and Tron. | `github.com/vilna-io/cryptostd/bip` |

The modules do not import each other.

## Usage

```bash
go get github.com/vilna-io/cryptostd/caip@latest
```

Tags are per module: `caip/v0.1.0`, `evm/v0.1.0`, and so on.

## Development

Tools and module tasks are shared through the root mise configuration and lockfile.
Each module keeps its own Go dependencies and minimum Go version.

From the repository root, run `mise install`, then `mise run //caip:check` for
one module or `mise run -j 1 '//...:check'` for all modules. Run all-module checks
serially because golangci-lint shares a process lock.

Everything runs from inside a module directory through [mise](https://mise.jdx.dev):

```bash
cd caip
mise install
mise run check      # lint, race-enabled tests with coverage, govulncheck
mise run test
mise run lint
mise run fmt
```

The linter configuration is the root `.golangci.yaml`; golangci-lint finds it by
searching upward from the module directory.

CI checks changed modules on pull requests and pushes to main. Changes to shared
tools, tasks, lint settings or workflows check every module. Documentation-only
changes skip Go checks. A manual CI run checks every module.

## Releases

Run **Release Go module** manually, selecting a module and its Go version
(for example, `caip` and `v0.1.0`). The workflow checks that module at the
selected source commit. Leave `publish` disabled to check without publishing.

With `publish` enabled on main, a successful check creates the
`<module>/<version>` tag at that same commit. Existing tags cannot be replaced.
Choose a semantic version compatible with the module path; a v2 or later release
requires Go's major-version path suffix. No registry upload or explicit Go-proxy
indexing is needed.

## Compatibility

Modules are versioned independently with `<module>/vX.Y.Z` tags. Their `go.mod`
files declare consumer minimums; mise locks the development compiler separately.
See each module README for supported formats and error compatibility caveats.

## Contributing

Open an issue for a reproducible bug or proposed API change, or submit a pull
request with behavior tests. Run the affected module's `mise run check` before
submitting.
Do not disclose suspected vulnerabilities or sensitive material in public issues.
