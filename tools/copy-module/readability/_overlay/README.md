# go-readability, as bdf builds it

This directory is a modified copy of [go-readability](https://codeberg.org/readeck/go-readability) (the package, `internal/re2go` and `render`, without the tests and the command), the release named in `UPSTREAM`, written by `go run ./tools/copy-module -name readability`. Do not edit it here: the command removes and writes it again. The changes are the patches of `tools/copy-module/readability/patches` and the files of `tools/copy-module/readability/_overlay`. converter/html extracts the article of a page with it (`ExtractArticle`).

go-readability is Copyright Radhi Fadlillah and its contributors, under the MIT License (`LICENSE`). The changes and the added files are Copyright The bdf Authors, under the same license. Each changed file says so in a `Modified for bdf` comment at its top, and each added file in an `Added for bdf` comment. The import paths `codeberg.org/readeck/go-readability/v2/...` are `github.com/shibukawa/bdf/internal/readability/...`, and the files are as gofmt writes them.

## What is changed

- `0001-no-slog`: the parser logs through `internal/slog`, which has the part of the API of `log/slog` that go-readability uses and logs nothing, instead of `log/slog`. bdf never sets `Parser.Logger`, whose default discarded every record, and `log/slog` was some 45 KB of the programs of the HTML converter.

- `0002-internal-dom`: go-readability works with the copy of go-shiori/dom (`internal/dom`), which leaves out its `Parse`: importing go-shiori/dom linked every legacy encoding of `golang.org/x/text` through `golang.org/x/net/html/charset` (see `internal/dom/README.md`). `Parser.Parse` reads its input as UTF-8 (`dom.FastParse`); bdf gives go-readability the trees it parses (`FromDocument`).

- `0003-json-ld-without-encoding-json`: the JSON-LD metadata of a page is read with `internal/minijson` (`Decoder.Any`, which reads as `json.Unmarshal` into an `any`) instead of `encoding/json`, whose reflection kept some 550 KB in the programs of the converters.

## Updating

```sh
go run ./tools/copy-module -name readability -version vX.Y.Z
go build ./... && go test ./converter/html/...
```

A patch that does not apply to the new release stops the command, as does a package of go-readability that the copied ones start importing.
