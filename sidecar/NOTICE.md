# Whatsmeow.NET bridge licensing

This archive contains `whatsmeow-bridge`, the Go bridge of [Whatsmeow.NET](https://github.com/Stertz/Whatsmeow.NET).

- The bridge's own source code is licensed under Zero-Clause BSD (0BSD). See `LICENSE`.
- The executable links [Whatsmeow](https://github.com/tulir/whatsmeow), licensed under MPL-2.0, and [libsignal-protocol-go](https://github.com/tulir/libsignal-protocol-go), licensed under GPL-3.0, along with other Go modules. The `licenses` directory contains the license files of every linked module.
- Because the executable links GPL-3.0 code, distribution of the executable is subject to the GPL-3.0.

The corresponding source code, with every Go module vendored, is published with each release as `whatsmeow-net-<version>-source.tar.gz` on the [releases page](https://github.com/Stertz/Whatsmeow.NET/releases). Build it with `go -C sidecar build -mod=vendor .`.
