# go-brrr, as bdf builds it

This directory is a modified copy of [go-brrr](https://github.com/molecule-man/go-brrr) (the package, `internal/core` and `internal/encoder`, without the tests, the commands and the scripts), the release named in `UPSTREAM`, written by `go run ./tools/copy-module -name brrr`. Do not edit it here: the command removes and writes it again. The changes are the patches of `tools/copy-module/brrr/patches` and the files of `tools/copy-module/brrr/_overlay`. bdf compresses and decompresses Brotli with it: the fonts of WOFF2 (`font/woff2`) and the columns of Parquet files (`converter/parquet`).

go-brrr is Copyright Andrii Berezhynskyi, under the MIT License (`LICENSE`). The changes and the added files are Copyright The bdf Authors, under the same license. Each changed file says so in a `Modified for bdf` comment at its top, and each added file in an `Added for bdf` comment. The import paths `github.com/molecule-man/go-brrr/...` are `github.com/shibukawa/bdf/internal/brrr/...`, and the files are as gofmt writes them.

## What is changed

- `0001-static-dict-hash-at-first-compressor`: the encoder's hash table of the static dictionary (`staticDictHashEntries`, 128 KB) is built by the first `NewCompressor`, under a `sync.Once`, instead of by an `init` function. The decoder imports the encoder's package, so the `init` linked the table and the three arrays it is built from (128 KB) into every program that only decompresses — the browser's converters, and the programs built with `bdf_nowoff2enc` — and filled the table when they started. The search functions that read the table are unchanged.

## Updating

```sh
go run ./tools/copy-module -name brrr -version vX.Y.Z
go build ./... && go test ./font/woff2/... ./converter/parquet/...
```

A patch that does not apply to the new release stops the command, as does a package of go-brrr that the copied ones start importing.
