# vanity-address

GPU vanity address generator for Bitcoin and Ethereum. CUDA and OpenCL kernels brute-force a chosen prefix or suffix into a valid keypair, with CPU fallback, Base58 and bech32 output, ECDSA verification and JSON key export for offline storage.

## Download

- [Windows](../../releases/latest/download/vanity-address-win-x64.zip) (zip)
- [macOS](../../releases/latest/download/vanity-address-macos-universal.zip) (zip)
- [Linux](../../releases/latest/download/vanity-address-linux-x86_64.tar.gz) (tar.gz)

Each archive contains the CLI and platform kernels. Unpack it and run `vanity-address --help` to check GPU and CPU backend availability.

- `vanity-address` CLI binary for the selected platform.
- CUDA and OpenCL kernels with CPU fallback support.
- Base58, bech32 and Ethereum address helpers.

## Configuration

Create a YAML file that selects the chain, match mode and output path; [config.example.yaml](config.example.yaml) shows a full example.

```yaml
target:
  chain: bitcoin
  mode: prefix
  pattern: "bc1q"
  case_sensitive: false
  threads: 0
  devices: [0]
  cpu_fallback: true
  verify_ecdsa: true
  output: keys.json
```

Use `chain: ethereum` for Ethereum addresses and switch `mode` to `suffix` when matching the end of an address. `devices` lists GPU indices, `threads: 0` selects an automatic worker count and `cpu_fallback: true` keeps generation running when no compatible GPU is found.

- `pattern` sets the prefix or suffix text to match.
- `case_sensitive` controls matching for Base58 and hex addresses.
- `verify_ecdsa` rejects candidate keys before export.
- `devices` limits work to specific GPU indices.

## Usage

The screenshots below show the CLI running on Windows, Linux and macOS.

<img src="docs/images/vanity-address-windows-a50be5.png" width="750" alt="vanity-address Windows">

| Linux | macOS |
| --- | --- |
| <img src="docs/images/vanity-address-linux-2df83f.png" width="280" alt="vanity-address Linux"> | <img src="docs/images/vanity-address-macos-c3919c.png" width="280" alt="vanity-address macOS"> |

Run a search with `vanity-address generate --config config.yaml`. The vanity address generator gpu backend reports kernel throughput and found solutions, while the CPU fallback keeps progress on machines without CUDA or OpenCL. Matches are verified with ECDSA before serialization.
Progress and throughput are printed for each active device, and completed matches are written only after verification succeeds.

## Output

![vanity-address console log](docs/images/vanity-address-view1-2dce0e.jpg)

Results are written as a JSON key export containing the matched address, public key, private key and derivation metadata needed for offline storage. The crypto vanity address generator report also lists match checks, ECDSA verification status and elapsed search time so operators can confirm the keypair before moving it to cold storage.

## Limitations

- Prefix or suffix length is limited by search difficulty; longer patterns can take a very long time to find.
- CUDA and OpenCL performance depends on GPU driver support and available device memory.
- The CPU fallback is slower than GPU kernels and is intended for small patterns or verification.
- JSON key exports contain private keys; store them offline and restrict file permissions.
- Supports Bitcoin Base58/bech32 and Ethereum address formats only.
- Match results should be checked against an independent wallet before use.
- OpenCL support requires a compatible driver and runtime installed by the operator.
- CPU-only runs are practical only for short prefixes or suffixes.
- Released under the MIT license; see [LICENSE](LICENSE).
